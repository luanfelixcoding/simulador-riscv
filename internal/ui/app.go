// Package desktop implementa a janela Fyne e mantém toda a máquina e os widgets na goroutine da interface. O relógio só agenda chamadas via fyne.Do.
package desktop

import (
	"fmt"
	"image/color"
	"io"
	"path/filepath"
	"slices"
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

const limitePadraoPassos = 100

type UI struct {
	Window                                 fyne.Window
	Engine                                 *visual.Engine
	Board                                  *Board
	Scroll                                 *container.Scroll
	Content                                fyne.CanvasObject
	play, one, phase, reset                *widget.Button
	examples                               *widget.Select
	programasLocais                        map[string]visual.Config
	status, counter, instruction, pc       *widget.Label
	transferKind, transferFrom, transferTo *widget.Label
	transferDetail, transferValue          *widget.Label
	transferMarker                         *canvas.Circle
	transferArrow                          *widget.Icon
	transferPath                           *fyne.Container
	bordaCabecalho                         *canvas.Rectangle
	corMarcador                            color.NRGBA
	playing, pending, closed               atomic.Bool
	done                                   chan struct{}
	lastStamp                              uint64
	lastArrivals                           int
	lastTransfer, seenFault                string
	selecting                              bool
	programLabel                           string
	lastTick                               time.Time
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
	cfg, err := configuracaoExemplo("instrucoes-iniciais.hex", limitePadraoPassos)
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
	u.bordaCabecalho = canvas.NewRectangle(color.Transparent)
	u.bordaCabecalho.CornerRadius = 9
	u.bordaCabecalho.StrokeColor = corHexadecimal(corBordaPainel)
	faixas := container.NewVBox(u.faixaPrograma(), u.faixaExecucao(), u.faixaAcompanhamento())
	top := container.NewPadded(container.NewStack(u.bordaCabecalho, faixas))
	diagram := container.NewBorder(nil, u.controlesDiagrama(), nil, nil, u.Scroll)
	u.Content = container.NewBorder(top, nil, nil, nil, diagram)
	u.Atualizar()
	return u, nil
}

func (u *UI) Atualizar() {
	u.playing.Store(u.Engine.Playing)
	e := u.Engine
	arrivals := e.ContarSinaisRecebidos()
	if e.Revision != u.lastStamp || arrivals != u.lastArrivals {
		u.lastStamp, u.lastArrivals = e.Revision, arrivals
		concluido := e.Concluido()
		stopped := concluido || e.Fault != nil || e.LimitReached
		importancia := widget.MediumImportance
		if concluido {
			importancia = widget.HighImportance
		}
		if u.reset.Importance != importancia {
			u.reset.Importance = importancia
			u.reset.Refresh()
		}
		for _, b := range []*widget.Button{u.one, u.phase} {
			if e.Playing || stopped {
				b.Disable()
			} else {
				b.Enable()
			}
		}
		if e.Playing {
			u.play.SetText("Pausar")
			u.play.Enable()
			u.examples.Disable()
		} else {
			u.play.SetText("Executar")
			if stopped {
				u.play.Disable()
			} else {
				u.play.Enable()
			}
			u.examples.Enable()
		}
		status := e.Situacao()
		if e.Current != nil {
			status += " · " + e.Stage.String()
		}
		u.status.SetText(status)
		u.counter.SetText(fmt.Sprintf("Passos: %d / %d", e.PassosVisiveis(), limitePadraoPassos))
		pc, instruction := e.State.PC, "—"
		if e.Current != nil {
			pc = e.Current.Result.PC
			instruction = e.Current.Result.Instrucao.FormatarInstrucao()
		} else if !e.State.Concluida {
			word, _ := e.State.LerPalavra(pc)
			if decoded, err := isa.Decodificar(word); err == nil {
				instruction = decoded.FormatarInstrucao()
			}
		}
		u.pc.SetText("PC " + visual.FormatarHexadecimal(pc))
		u.instruction.SetText(instruction)
		if e.Fault != nil && u.seenFault != e.Fault.Error() {
			u.seenFault = e.Fault.Error()
			dialog.ShowError(e.Fault, u.Window)
		}
	}
	u.atualizarTransferencia()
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
		if err := u.CarregarDoLeitor(reader.URI().Name(), reader); err != nil {
			dialog.ShowError(err, u.Window)
		}
	}, u.Window)
	d.SetTitleText("Adicionar programa .hex")
	d.SetConfirmText("Adicionar")
	d.SetFilter(storage.NewExtensionFileFilter([]string{".hex"}))
	d.Resize(fyne.NewSize(900, 600))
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
	nome := cfg.Name
	extensao := filepath.Ext(nome)
	base := strings.TrimSuffix(nome, extensao)
	for numero := 2; slices.Contains(u.examples.Options, nome); numero++ {
		if existente, ok := u.programasLocais[nome]; ok && slices.Equal(existente.Words, words) {
			break
		}
		nome = fmt.Sprintf("%s (%d)%s", base, numero, extensao)
	}
	if _, existe := u.programasLocais[nome]; !existe {
		u.examples.SetOptions(append(u.examples.Options, nome))
	}
	u.programasLocais[nome] = u.Engine.Config
	u.seenFault = ""
	u.mostrarPrograma(nome)
	u.Atualizar()
	return nil
}
