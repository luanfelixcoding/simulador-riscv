// Package desktop implementa a janela Fyne e mantém toda a máquina e os widgets na goroutine da interface. O relógio só agenda chamadas via fyne.Do.
package desktop

import (
	"fmt"
	"image/color"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	isa "simriscv/internal/isa"
	loader "simriscv/internal/loader"
	"simriscv/internal/visual"
	"simriscv/programs"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type desktopTheme struct{ fyne.Theme }

func (t desktopTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNamePrimary:
		return corHexadecimal("#1d4ed8")
	case theme.ColorNameBackground, theme.ColorNameInputBackground:
		return color.White
	case theme.ColorNameForeground:
		return corHexadecimal("#1c2c42")
	case theme.ColorNameDisabled:
		return corHexadecimal("#748398")
	case theme.ColorNameSeparator:
		return corHexadecimal("#aab8c9")
	}
	return t.Theme.Color(n, theme.VariantLight)
}

type accentTheme struct {
	fyne.Theme
	primary, foreground, input color.Color
}

func (t accentTheme) Color(n fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNamePrimary:
		return t.primary
	case theme.ColorNameForeground:
		return t.foreground
	case theme.ColorNameInputBackground:
		return t.input
	}
	return t.Theme.Color(n, v)
}

type UI struct {
	Window                                                fyne.Window
	Engine                                                *visual.Engine
	Board                                                 *Board
	Scroll                                                *container.Scroll
	Content                                               fyne.CanvasObject
	play, pause, one, phase, reset                        *widget.Button
	examples                                              *widget.Select
	status, counter, instruction, transfer, transferValue *widget.Label
	transferKind                                          *widget.Label
	speedValue                                            *widget.Label
	playing, pending, closed                              atomic.Bool
	done                                                  chan struct{}
	lastStamp                                             uint64
	lastArrivals                                          int
	lastTransfer, seenFault                               string
	selecting                                             bool
	lastTick                                              time.Time
}

func Executar() {
	a := app.NewWithID("br.edu.simriscv.desktop")
	a.Settings().SetTheme(desktopTheme{theme.LightTheme()})
	w := a.NewWindow("Simulador RISC-V · quadro da máquina")
	u, err := NovaInterface(w)
	if err != nil {
		dialog.ShowError(err, w)
		w.Resize(fyne.NewSize(700, 400))
		w.ShowAndRun()
		return
	}
	w.SetContent(u.Content)
	w.Resize(fyne.NewSize(1440, 1000))
	w.SetOnClosed(u.Encerrar)
	u.IniciarRelogio()
	w.ShowAndRun()
}

func configuracaoExemplo(name string, limit int) (visual.Config, error) {
	cfg := visual.Config{Name: name, Limit: limit}
	file := name
	if name == "Temporizador · mínimo da lista" {
		file = "minimo-lista.hex"
		cfg.Period = 8
	}
	data, err := programs.Files.Open(file)
	if err != nil {
		return cfg, err
	}
	defer data.Close()
	cfg.Words, err = loader.LerHex(data)
	if err != nil {
		return cfg, err
	}
	if file == "vram-es.hex" {
		cfg.Input = "A"
	}
	if cfg.Period > 0 {
		data, err := programs.Files.Open("tratador-temporizador.hex")
		if err != nil {
			return cfg, err
		}
		defer data.Close()
		cfg.Handler, err = loader.LerHex(data)
		if err != nil {
			return cfg, err
		}
	}
	return cfg, nil
}

func NovaInterface(w fyne.Window) (*UI, error) {
	cfg, err := configuracaoExemplo("instrucoes-iniciais.hex", 100)
	if err != nil {
		return nil, err
	}
	e, err := visual.NovoMotor(cfg)
	if err != nil {
		return nil, err
	}
	u := &UI{Window: w, Engine: e, done: make(chan struct{}), lastStamp: ^uint64(0)}
	u.Board = NovoQuadro(e)
	u.Scroll = container.NewScroll(u.Board)
	u.Board.OnPan = func(d fyne.Delta) {
		u.Scroll.Offset.X = fyne.Max(0, fyne.Min(u.Board.Size().Width-u.Scroll.Size().Width, u.Scroll.Offset.X-d.DX))
		u.Scroll.Offset.Y = fyne.Max(0, fyne.Min(u.Board.Size().Height-u.Scroll.Size().Height, u.Scroll.Offset.Y-d.DY))
		u.Scroll.Refresh()
	}
	title := canvas.NewText("Simulador RISC-V", corHexadecimal("#172c48"))
	title.TextSize = 21
	title.TextStyle.Bold = true
	entries, _ := programs.Files.ReadDir(".")
	var names []string
	for _, f := range entries {
		if !f.IsDir() && strings.HasSuffix(f.Name(), ".hex") && f.Name() != "tratador-temporizador.hex" {
			names = append(names, f.Name())
		}
	}
	sort.Strings(names)
	names = append(names, "Temporizador · mínimo da lista")
	u.examples = widget.NewSelect(names, nil)
	u.examples.PlaceHolder = "Escolha um exemplo"
	examplePanel := container.NewThemeOverride(container.NewBorder(nil, nil, widget.NewLabel("Exemplo"), nil, u.examples), accentTheme{theme.LightTheme(), corHexadecimal("#173d78"), corHexadecimal("#173d78"), corHexadecimal("#e8efff")})
	examplePanel = container.NewThemeOverride(container.NewPadded(container.NewStack(canvas.NewRectangle(corHexadecimal("#e8efff")), examplePanel)), desktopTheme{theme.LightTheme()})
	header := container.NewBorder(nil, nil, container.NewVBox(title), container.NewHBox(widget.NewButton("Abrir .hex", u.abrirPrograma), widget.NewButton("Configurações", u.abrirConfiguracoes)), examplePanel)
	u.play = widget.NewButton("Executar", func() { u.Engine.Iniciar(false); u.lastTick = time.Now(); u.Atualizar() })
	u.play.Importance = widget.HighImportance
	u.pause = widget.NewButton("Pausar", func() { u.Engine.Pausar(); u.Atualizar() })
	u.one = widget.NewButton("Passo", func() { u.Engine.Iniciar(true); u.lastTick = time.Now(); u.Atualizar() })
	u.phase = widget.NewButton("Avançar etapa", func() { u.Engine.AvancarEtapa(); u.Atualizar() })
	u.reset = widget.NewButton("Reiniciar", func() {
		if err := u.Engine.Reiniciar(); err != nil {
			dialog.ShowError(err, w)
		}
		u.seenFault = ""
		u.lastStamp = ^uint64(0)
		u.Atualizar()
	})
	animated := widget.NewCheck("Animar dados", func(v bool) { u.Engine.DefinirAnimacao(v); u.Atualizar() })
	animated.Checked = true
	runRow := container.NewHBox(u.play, u.pause, u.one, u.phase, u.reset, animated, layout.NewSpacer(), widget.NewButton("Memória", u.abrirMemoria), widget.NewButton("Saídas e histórico", u.abrirSaidas))
	speed := widget.NewSlider(.25, 4)
	speed.Step = .25
	speed.Value = 1
	u.speedValue = widget.NewLabel("1×")
	u.speedValue.TextStyle.Bold = true
	speed.OnChanged = func(v float64) { u.Engine.Speed = v; u.speedValue.SetText(fmt.Sprintf("%g×", v)) }
	speedBox := container.NewGridWrap(fyne.NewSize(150, 36), speed)
	speedPanel := container.NewThemeOverride(container.NewHBox(widget.NewLabel("Velocidade"), speedBox, u.speedValue), accentTheme{theme.LightTheme(), corHexadecimal("#a14d00"), corHexadecimal("#683504"), corHexadecimal("#ffdfa3")})
	amber := canvas.NewRectangle(corHexadecimal("#fff0cb"))
	amber.StrokeColor = corHexadecimal("#b76a12")
	amber.StrokeWidth = 2
	amber.CornerRadius = 8
	speedControl := container.NewStack(amber, container.NewPadded(speedPanel))
	u.counter = widget.NewLabel("")
	u.counter.TextStyle.Monospace = true
	decimal := widget.NewCheck("Valores em decimal com sinal", func(v bool) { u.Board.Decimal = v; u.Board.Refresh() })
	zoom := container.NewHBox(widget.NewButton("−", func() { u.Board.DefinirZoom(u.Board.Zoom - .25); u.Scroll.Refresh() }), widget.NewButton("+", func() { u.Board.DefinirZoom(u.Board.Zoom + .25); u.Scroll.Refresh() }), widget.NewButton("Ajustar à janela", func() {
		size := u.Scroll.Size()
		u.Board.DefinirZoom(fyne.Min(size.Width/boardMinWidth, size.Height/boardMinHeight))
		u.Scroll.Offset = fyne.Position{}
		u.Scroll.Refresh()
	}))
	options := container.NewHBox(speedControl, container.NewGridWrap(fyne.NewSize(220, 36), u.counter), decimal, layout.NewSpacer(), zoom)
	u.status = widget.NewLabel("")
	u.status.TextStyle.Bold = true
	u.status.Truncation = fyne.TextTruncateEllipsis
	u.instruction = widget.NewLabel("")
	u.instruction.TextStyle.Monospace = true
	u.instruction.Truncation = fyne.TextTruncateEllipsis
	stateRow := container.NewBorder(nil, nil, container.NewGridWrap(fyne.NewSize(280, 36), u.status), nil, u.instruction)
	u.transferKind = widget.NewLabel("TRANSFERÊNCIA")
	u.transferKind.TextStyle.Bold = true
	u.transferKind.Truncation = fyne.TextTruncateEllipsis
	u.transfer = widget.NewLabel("Origem → destino")
	u.transfer.Truncation = fyne.TextTruncateEllipsis
	u.transferValue = widget.NewLabel("—")
	u.transferValue.TextStyle = fyne.TextStyle{Monospace: true, Bold: true}
	whiteTheme := accentTheme{desktopTheme{theme.LightTheme()}, corHexadecimal("#ffca58"), color.White, corHexadecimal("#173356")}
	kindColumn := container.NewGridWrap(fyne.NewSize(160, 36), u.transferKind)
	valueColumn := container.NewGridWrap(fyne.NewSize(160, 36), u.transferValue)
	transferRow := container.NewBorder(nil, nil, kindColumn, valueColumn, u.transfer)
	band := container.NewStack(canvas.NewRectangle(corHexadecimal("#173356")), container.NewPadded(transferRow))
	bandTheme := container.NewThemeOverride(band, whiteTheme)
	top := container.NewVBox(container.NewPadded(header), runRow, options, stateRow, bandTheme)
	u.Content = container.NewBorder(top, nil, nil, nil, u.Scroll)
	u.examples.OnChanged = func(name string) {
		if u.selecting {
			return
		}
		u.Engine.Pausar()
		cfg, err := configuracaoExemplo(name, u.Engine.Config.Limit)
		if err == nil {
			err = u.Engine.Carregar(cfg)
		}
		if err != nil {
			dialog.ShowError(err, w)
		} else {
			u.seenFault = ""
		}
		u.Atualizar()
	}
	u.selecting = true
	u.examples.SetSelected("instrucoes-iniciais.hex")
	u.selecting = false
	u.Atualizar()
	return u, nil
}

func (u *UI) Atualizar() {
	u.playing.Store(u.Engine.Playing)
	e := u.Engine
	arrivals := e.ContarSinaisRecebidos()
	if e.Revision != u.lastStamp || arrivals != u.lastArrivals {
		u.lastStamp, u.lastArrivals = e.Revision, arrivals
		disabled := e.Playing || e.Concluido() || e.Fault != nil || e.LimitReached
		for _, b := range []*widget.Button{u.play, u.one, u.phase} {
			if disabled {
				b.Disable()
			} else {
				b.Enable()
			}
		}
		if e.Playing {
			u.pause.Enable()
			u.examples.Disable()
		} else {
			u.pause.Disable()
			u.examples.Enable()
		}
		status := e.Situacao()
		if e.Current != nil {
			status += " · " + e.Stage.String()
		}
		u.status.SetText(status)
		u.counter.SetText(fmt.Sprintf("Passos: %d / %d", e.PassosVisiveis(), e.Config.Limit))
		state := e.EstadoVisivel()
		pc := state.PC
		if e.Current != nil {
			pc = e.Current.Result.PC
		}
		word, _ := state.LerPalavra(pc)
		decoded, err := isa.Decodificar(word)
		line := fmt.Sprintf("%s · PC 0x%08x", e.Config.Name, pc)
		if e.Current != nil {
			line += " · " + e.Current.Result.Instrucao.FormatarInstrucao()
		} else if !state.Concluida && err == nil {
			line += " · " + decoded.FormatarInstrucao()
		}
		u.instruction.SetText(line)
		if e.Fault != nil && u.seenFault != e.Fault.Error() {
			u.seenFault = e.Fault.Error()
			dialog.ShowError(e.Fault, u.Window)
		}
	}
	packet, ok := u.Engine.PacoteAtual()
	key := ""
	if ok {
		key = packet.Route + packet.Value + packet.Detail
	}
	if key != u.lastTransfer || !ok {
		u.lastTransfer = key
		if ok {
			u.transferKind.SetText(packet.Kind)
			u.transfer.SetText(packet.From + " → " + packet.To + " · " + packet.Detail)
			u.transferValue.SetText(packet.Value)
		} else {
			u.transferKind.SetText("TRANSFERÊNCIA")
			u.transfer.SetText("Aguardando transferência de dados.")
			u.transferValue.SetText("—")
		}
	}
	u.Board.Refresh()
}

// StartClock mantém no máximo um frame pendente. Toda mutação da GUI e da CPU
// ocorre dentro de fyne.Do, sem acesso concorrente a Maquina.
func (u *UI) IniciarRelogio() {
	u.lastTick = time.Now()
	go func() {
		ticker := time.NewTicker(time.Second / 60)
		defer ticker.Stop()
		for {
			select {
			case <-u.done:
				return
			case <-ticker.C:
				if !u.playing.Load() || u.closed.Load() || !u.pending.CompareAndSwap(false, true) {
					continue
				}
				fyne.Do(func() {
					defer u.pending.Store(false)
					if u.closed.Load() {
						return
					}
					now := time.Now()
					dt := now.Sub(u.lastTick)
					u.lastTick = now
					u.Engine.AtualizarTempo(dt)
					u.Atualizar()
				})
			}
		}
	}()
}
func (u *UI) Encerrar() {
	if u.closed.CompareAndSwap(false, true) {
		close(u.done)
	}
}

func (u *UI) abrirPrograma() {
	u.Engine.Pausar()
	u.Atualizar()
	d := dialog.NewFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err != nil {
			dialog.ShowError(err, u.Window)
			return
		}
		if reader == nil {
			return
		}
		defer reader.Close()
		words, err := loader.LerHex(reader)
		if err == nil {
			cfg := u.Engine.Config
			cfg.Name = reader.URI().Name()
			cfg.Words = words
			err = u.Engine.Carregar(cfg)
		}
		if err != nil {
			dialog.ShowError(err, u.Window)
		} else {
			u.seenFault = ""
			u.selecting = true
			u.examples.ClearSelected()
			u.selecting = false
		}
		u.Atualizar()
	}, u.Window)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".hex"}))
	d.Resize(fyne.NewSize(900, 600))
	d.Show()
}

func (u *UI) abrirConfiguracoes() {
	u.Engine.Pausar()
	u.Atualizar()
	cfg := u.Engine.Config
	input := widget.NewEntry()
	input.SetText(cfg.Input)
	period := widget.NewEntry()
	period.SetText(strconv.FormatUint(uint64(cfg.Period), 10))
	limit := widget.NewEntry()
	limit.SetText(strconv.Itoa(cfg.Limit))
	enabled := widget.NewCheck("Habilitar temporizador", nil)
	enabled.SetChecked(cfg.Period > 0)
	handler := append([]uint32(nil), cfg.Handler...)
	handlerName := widget.NewLabel("Nenhum tratador selecionado")
	if len(handler) > 0 {
		handlerName.SetText(fmt.Sprintf("Tratador carregado: %d palavras", len(handler)))
	}
	choose := widget.NewButton("Selecionar tratador .hex", func() {
		d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, u.Window)
				return
			}
			if r == nil {
				return
			}
			defer r.Close()
			h, err := loader.LerHex(r)
			if err != nil {
				dialog.ShowError(err, u.Window)
				return
			}
			handler = h
			handlerName.SetText(r.URI().Name())
		}, u.Window)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".hex"}))
		d.Show()
	})
	locked := u.Engine.Steps > 0
	if locked {
		input.Disable()
		period.Disable()
		enabled.Disable()
		choose.Disable()
	}
	info := "Apenas ASCII. Período e tratador são opcionais e fornecidos juntos."
	if locked {
		info = "Entrada e temporizador bloqueados: reinicie para reconfigurar. O limite pode ser aumentado para continuar."
	}
	content := container.NewVBox(widget.NewLabel(info), widget.NewForm(widget.NewFormItem("Entrada inicial", input), widget.NewFormItem("Limite de passos", limit), widget.NewFormItem("Período do temporizador", period)), enabled, container.NewHBox(choose, handlerName), widget.NewLabel("Vetor 0x0007f000 · máximo de 1024 palavras · retorno por SW em 0x0009fc0c"))
	var d *dialog.CustomDialog
	apply := widget.NewButton("Aplicar", func() {
		n, err := strconv.Atoi(strings.TrimSpace(limit.Text))
		if err != nil || n < 1 || n > 1000000 {
			dialog.ShowError(fmt.Errorf("limite: informe de 1 a 1000000"), u.Window)
			return
		}
		if locked {
			err = u.Engine.DefinirLimite(n)
		} else {
			candidate := cfg
			candidate.Input = input.Text
			candidate.Limit = n
			candidate.Period = 0
			candidate.Handler = nil
			if enabled.Checked {
				v, parseErr := strconv.ParseUint(strings.TrimSpace(period.Text), 10, 32)
				if parseErr != nil || v == 0 {
					dialog.ShowError(fmt.Errorf("período deve ser positivo"), u.Window)
					return
				}
				candidate.Period = uint32(v)
				candidate.Handler = handler
			}
			err = u.Engine.Carregar(candidate)
		}
		if err != nil {
			dialog.ShowError(err, u.Window)
			return
		}
		u.seenFault = ""
		u.Atualizar()
		d.Hide()
	})
	apply.Importance = widget.HighImportance
	d = dialog.NewCustom("Configurações de execução", "Cancelar", container.NewVBox(content, apply), u.Window)
	d.Resize(fyne.NewSize(860, 500))
	d.Show()
}

func (u *UI) abrirMemoria() {
	u.Engine.Pausar()
	u.Atualizar()
	state := u.Engine.EstadoVisivel()
	address := widget.NewEntry()
	address.SetText(visual.FormatarHexadecimal(state.PC))
	result := widget.NewLabel("")
	result.TextStyle.Monospace = true
	result.Wrapping = fyne.TextWrapWord
	consultar := func() {
		s := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(address.Text)), "0x")
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil || v%4 != 0 {
			result.SetText("Informe um endereço hexadecimal válido, múltiplo de 4.")
			return
		}
		var out strings.Builder
		fmt.Fprintln(&out, "Endereço    Bytes +0 +1 +2 +3    Palavra")
		for i := uint64(0); i < 16; i++ {
			a := v + i*4
			if a > 0xffffffff {
				break
			}
			word, err := state.LerPalavra(uint32(a))
			if err != nil {
				fmt.Fprintf(&out, "%08x    %s\n", a, err)
				continue
			}
			fmt.Fprintf(&out, "%08x    %02x %02x %02x %02x        %08x\n", a, byte(word), byte(word>>8), byte(word>>16), byte(word>>24), word)
		}
		result.SetText(out.String())
	}
	address.OnSubmitted = func(string) { consultar() }
	consultar()
	content := container.NewBorder(container.NewVBox(widget.NewLabel("Inspeção sem efeitos colaterais. Entrada de E/S não é consumida."), container.NewBorder(nil, nil, widget.NewLabel("Endereço hex"), widget.NewButton("Consultar", consultar), address)), widget.NewLabel("RAM 00000000–0007ffff · VRAM 00080000–0008ffff · E/S: 0009fc00/04/08/0c"), nil, nil, container.NewScroll(result))
	d := dialog.NewCustom("Memória · instantâneo pausado", "Fechar", content, u.Window)
	d.Resize(fyne.NewSize(900, 600))
	d.Show()
}

func (u *UI) abrirSaidas() {
	u.Engine.Pausar()
	u.Atualizar()
	state := u.Engine.EstadoVisivel()
	criarRotulo := func(text string) fyne.CanvasObject {
		l := widget.NewLabel(text)
		l.TextStyle.Monospace = true
		l.Wrapping = fyne.TextWrapBreak
		return container.NewScroll(l)
	}
	context := "Nenhuma interrupção registrada."
	if state.Interrupcao.Atendidas > 0 {
		var b strings.Builder
		fmt.Fprintf(&b, "PC salvo: %08x\n", state.Interrupcao.PCSalvo)
		for i, v := range state.Interrupcao.RegistradoresSalvos {
			fmt.Fprintf(&b, "x%-2d = %08x (%d)\n", i, v, int32(v))
		}
		context = b.String()
	}
	tabs := container.NewAppTabs(container.NewTabItem("VRAM ASCII", criarRotulo(state.TextoVRAM)), container.NewTabItem("Saída E/S", criarRotulo(state.Saida)), container.NewTabItem("Histórico", criarRotulo(strings.Join(u.Engine.History, "\n"))), container.NewTabItem("Contexto salvo", criarRotulo(context)))
	d := dialog.NewCustom("Saídas completas e histórico · últimos 500 passos", "Fechar", tabs, u.Window)
	d.Resize(fyne.NewSize(1000, 650))
	d.Show()
}

// LoadReader é útil para testes e integrações locais que já possuem um leitor.
func (u *UI) CarregarDoLeitor(name string, r io.Reader) error {
	words, err := loader.LerHex(r)
	if err != nil {
		return err
	}
	cfg := u.Engine.Config
	cfg.Name = filepath.Base(name)
	cfg.Words = words
	if err = u.Engine.Carregar(cfg); err != nil {
		return err
	}
	u.seenFault = ""
	u.selecting = true
	u.examples.ClearSelected()
	u.selecting = false
	u.Atualizar()
	return nil
}
