package desktop

import (
	"fmt"
	"image/color"
	"strings"
	"time"
	"unicode"

	"simriscv/internal/visual"
	"simriscv/programs"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (u *UI) faixaPrograma() fyne.CanvasObject {
	const inicial = "Instruções iniciais"
	nomes := map[string]string{
		"instrucoes-iniciais.hex":    inicial,
		"instrucoes-completas.hex":   "Instruções completas",
		"memoria.hex":                "Acessos à memória",
		"minimo-lista.hex":           "Mínimo da lista",
		"teste-todas-instrucoes.hex": "Todas as instruções",
		"vram-es.hex":                "VRAM e E/S",
	}
	entries, _ := programs.Files.ReadDir(".")
	opcoes := make([]string, 0, len(entries))
	arquivos := make(map[string]string, len(entries))
	for _, entry := range entries {
		arquivo := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(arquivo, ".hex") || arquivo == "tratador-temporizador.hex" {
			continue
		}
		nome, existe := nomes[arquivo]
		if !existe {
			nome = arquivo
		}
		opcoes = append(opcoes, nome)
		arquivos[nome] = arquivo
	}
	const timer = "Temporizador · mínimo da lista"
	opcoes = append(opcoes, timer)
	arquivos[timer] = timer
	u.programasLocais = make(map[string]visual.Config)
	u.examples = widget.NewSelect(opcoes, func(nome string) {
		if u.selecting || nome == "" {
			return
		}
		u.Engine.Pausar()
		cfg, importado := u.programasLocais[nome]
		var err error
		if importado {
			cfg.Limit = u.Engine.Config.Limit
		} else {
			cfg, err = configuracaoExemplo(arquivos[nome], u.Engine.Config.Limit)
		}
		if err == nil {
			err = u.Engine.Carregar(cfg)
		}
		if err != nil {
			u.mostrarPrograma(u.programLabel)
			dialog.ShowError(err, u.Window)
		} else {
			u.programLabel = nome
			u.seenFault = ""
		}
		u.Atualizar()
	})
	u.mostrarPrograma(inicial)

	title := canvas.NewText("Simulador RISC-V", corHexadecimal("#172c48"))
	title.TextSize = 21
	title.TextStyle.Bold = true
	seletor := container.NewThemeOverride(container.NewGridWrap(fyne.NewSize(260, 36), u.examples), temaSeletor(false))
	adicionar := widget.NewButton("Adicionar .hex", u.abrirPrograma)
	acoes := container.NewHBox(seletor, adicionar, widget.NewButton("Configurações", u.abrirConfiguracoes))
	marca := container.NewHBox(container.NewCenter(title), u.controleTema(title, seletor))
	return container.NewPadded(container.NewBorder(nil, nil, marca, acoes))
}

func (u *UI) mostrarPrograma(nome string) {
	u.programLabel = nome
	u.selecting = true
	u.examples.SetSelected(nome)
	u.selecting = false
}

func (u *UI) faixaExecucao() fyne.CanvasObject {
	u.play = widget.NewButton("Executar", func() {
		if u.Engine.Playing {
			u.Engine.Pausar()
		} else {
			u.Engine.Iniciar(false)
			u.lastTick = time.Now()
		}
		u.Atualizar()
	})
	u.play.Importance = widget.HighImportance
	u.one = widget.NewButton("Uma instrução", func() {
		u.Engine.Iniciar(true)
		u.lastTick = time.Now()
		u.Atualizar()
	})
	u.phase = widget.NewButton("Uma etapa", func() {
		u.Engine.AvancarEtapa()
		u.lastTick = time.Now()
		u.Atualizar()
	})
	u.reset = widget.NewButton("Reiniciar", func() {
		if err := u.Engine.Reiniciar(); err != nil {
			dialog.ShowError(err, u.Window)
		}
		u.seenFault = ""
		u.Atualizar()
	})

	speed := widget.NewSlider(.25, 4)
	speed.Step = .25
	speed.Value = u.Engine.Speed
	valor := novoRotulo(fmt.Sprintf("%g×", speed.Value), fyne.TextStyle{Bold: true})
	speed.OnChanged = func(v float64) {
		u.Engine.Speed = v
		valor.SetText(fmt.Sprintf("%g×", v))
	}
	speedBox := container.NewGridWrap(fyne.NewSize(108, 30), speed)
	speedLabel := container.NewGridWrap(fyne.NewSize(56, 30), valor)
	speedPanel := container.NewThemeOverride(container.NewHBox(widget.NewLabel("Velocidade"), speedBox, speedLabel),
		accentTheme{theme.LightTheme(), corHexadecimal("#a14d00"), corHexadecimal("#683504"), corHexadecimal("#ffdfa3")})
	amber := canvas.NewRectangle(corHexadecimal("#fff0cb"))
	amber.StrokeColor = corHexadecimal("#b76a12")
	amber.StrokeWidth = 1
	amber.CornerRadius = 7
	speedControl := container.NewStack(amber, speedPanel)
	acoes := container.NewHBox(container.NewGridWrap(fyne.NewSize(96, 36), u.play), u.one, u.phase, u.reset, container.NewCenter(speedControl))
	inspecao := container.NewHBox(widget.NewButton("Memória", u.abrirMemoria), widget.NewButton("Saídas e histórico", u.abrirSaidas))
	return container.NewPadded(container.NewBorder(nil, nil, acoes, inspecao))
}

func (u *UI) faixaAcompanhamento() fyne.CanvasObject {
	bold := fyne.TextStyle{Bold: true}
	mono := fyne.TextStyle{Monospace: true}
	u.status = novoRotulo("", bold)
	u.instruction = novoRotulo("", fyne.TextStyle{Monospace: true, Bold: true})
	u.pc = novoRotulo("", mono)
	u.counter = novoRotulo("", mono)
	u.counter.Alignment = fyne.TextAlignTrailing
	instrucaoAtual := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(214, 30), u.status),
		container.NewGridWrap(fyne.NewSize(230, 30), u.instruction),
		container.NewGridWrap(fyne.NewSize(144, 30), u.pc),
	)
	contagem := container.NewGridWrap(fyne.NewSize(190, 30), u.counter)
	instrucao := container.NewBorder(nil, nil, instrucaoAtual, contagem)

	u.transferMarker = canvas.NewCircle(color.Transparent)
	u.transferKind = novoRotulo("Transferência", bold)
	u.transferFrom = widget.NewLabel("Aguardando transferência de dados.")
	u.transferTo = widget.NewLabel("")
	u.transferArrow = widget.NewIcon(theme.NavigateNextIcon())
	u.transferArrow.Hide()
	u.transferPath = container.NewHBox(u.transferFrom, u.transferArrow, u.transferTo)
	u.transferDetail = novoRotulo("", bold)
	u.transferValue = novoRotulo("—", fyne.TextStyle{Monospace: true, Bold: true})
	u.transferValue.Alignment = fyne.TextAlignTrailing
	marcador := container.NewCenter(container.NewGridWrap(fyne.NewSize(10, 10), u.transferMarker))
	tipo := container.NewHBox(marcador, container.NewGridWrap(fyne.NewSize(123, 30), u.transferKind))
	transferencia := container.NewHBox(
		tipo,
		container.NewGridWrap(fyne.NewSize(346, 30), u.transferPath),
		container.NewGridWrap(fyne.NewSize(152, 30), u.transferDetail),
		container.NewGridWrap(fyne.NewSize(134, 30), u.transferValue),
	)

	bg := canvas.NewRectangle(corHexadecimal("#173356"))
	bg.CornerRadius = 8
	whiteTheme := accentTheme{desktopTheme{theme.LightTheme()}, corHexadecimal("#ffca58"), color.White, corHexadecimal("#173356")}
	painel := container.NewThemeOverride(container.NewVBox(instrucao, transferencia), whiteTheme)
	return container.NewPadded(container.NewStack(bg, container.NewPadded(painel)))
}

func (u *UI) controlesDiagrama() fyne.CanvasObject {
	decimal := widget.NewCheck("Decimal", func(v bool) { u.Board.Decimal = v; u.Board.Refresh() })
	animated := widget.NewCheck("Animar dados", func(v bool) { u.Engine.DefinirAnimacao(v); u.Atualizar() })
	animated.Checked = u.Engine.Animated
	zoom := container.NewHBox(
		widget.NewLabel("Zoom"),
		widget.NewButton("-", func() { u.Board.DefinirZoom(u.Board.Zoom - .25); u.Scroll.Refresh() }),
		widget.NewButton("+", func() { u.Board.DefinirZoom(u.Board.Zoom + .25); u.Scroll.Refresh() }),
		widget.NewButton("Ajustar à janela", func() {
			size := u.Scroll.Size()
			u.Board.DefinirZoom(fyne.Min(size.Width/boardMinWidth, size.Height/boardMinHeight))
			u.Scroll.Offset = fyne.Position{}
			u.Scroll.Refresh()
		}),
	)
	corFundo := corHexadecimal("#173356")
	fundo := canvas.NewRectangle(corFundo)
	fundo.CornerRadius = 9
	fundo.StrokeColor = corHexadecimal(corBordaPainel)
	fundo.StrokeWidth = 1
	tema := temaRodape{accentTheme{desktopTheme{theme.LightTheme()}, corHexadecimal("#1d4ed8"), color.White, corFundo}}
	controles := container.NewThemeOverride(container.NewHBox(decimal, animated, layout.NewSpacer(), zoom), tema)
	return container.NewPadded(container.NewStack(fundo, container.NewPadded(controles)))
}

type temaRodape struct{ accentTheme }

func (t temaRodape) Color(nome fyne.ThemeColorName, variante fyne.ThemeVariant) color.Color {
	if nome == theme.ColorNameButton {
		return corHexadecimal("#325478")
	}
	return t.accentTheme.Color(nome, variante)
}

func novoRotulo(text string, style fyne.TextStyle) *widget.Label {
	w := widget.NewLabel(text)
	w.TextStyle = style
	w.Truncation = fyne.TextTruncateEllipsis
	return w
}

func (u *UI) atualizarTransferencia() {
	packet, ok := u.Engine.PacoteAtual()
	key := ""
	if ok {
		key = packet.Route + "|" + packet.From + "|" + packet.To + "|" + packet.Value
	}
	if key == u.lastTransfer {
		return
	}
	u.lastTransfer = key
	if !ok {
		u.transferMarker.FillColor = color.Transparent
		u.corMarcador = color.NRGBA{}
		u.transferMarker.StrokeWidth = 0
		u.transferMarker.Refresh()
		u.transferKind.SetText("Transferência")
		u.transferFrom.SetText("Aguardando transferência de dados.")
		u.transferArrow.Hide()
		u.transferTo.SetText("")
		u.transferPath.Refresh()
		u.transferDetail.SetText("")
		u.transferValue.SetText("—")
		return
	}

	var tipo string
	for _, rota := range u.Board.rotas {
		if rota.id == packet.Route {
			tipo = rota.kind
			break
		}
	}
	u.corMarcador = corRota(tipo)
	u.transferMarker.FillColor = u.Board.corTemaQuadro(u.corMarcador)
	u.transferMarker.StrokeColor = corHexadecimal("#dce8fb")
	u.transferMarker.StrokeWidth = 1
	u.transferMarker.Refresh()
	categoria := "Endereço"
	switch tipo {
	case wireData:
		categoria = "Dados"
	case wireControl:
		categoria = "Controle"
	case wireInterrupt:
		categoria = "Interrupção"
	}
	origem, destino := packet.From, packet.To
	if strings.HasPrefix(packet.Route, "regs_") || packet.Route == "cpu_data" {
		origem = "Registradores (" + origem + ")"
	}
	if packet.Route == "wb_regs" {
		destino = "Registradores (" + destino + ")"
	}
	detalhe := []rune(strings.ToLower(packet.Kind))
	if len(detalhe) > 0 {
		detalhe[0] = unicode.ToUpper(detalhe[0])
	}
	if strings.HasPrefix(packet.Kind, "OPERANDO ") {
		detalhe[len(detalhe)-1] = unicode.ToUpper(detalhe[len(detalhe)-1])
	}
	u.transferKind.SetText(categoria)
	u.transferFrom.SetText(origem)
	u.transferTo.SetText(destino)
	u.transferArrow.Show()
	u.transferPath.Refresh()
	u.transferDetail.SetText(string(detalhe))
	u.transferValue.SetText(packet.Value)
}
