package desktop

import (
	"fmt"
	"strconv"
	"strings"

	loader "simriscv/internal/loader"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (u *UI) abrirConfiguracoes() {
	u.Engine.Pausar()
	u.Atualizar()

	cfg := u.Engine.Config
	bloqueado := u.Engine.Steps > 0
	limite := widget.NewEntry()
	limite.SetText(strconv.Itoa(cfg.Limit))
	entrada := widget.NewEntry()
	entrada.SetPlaceHolder("Digite o texto inicial")
	entrada.SetText(cfg.Input)
	if bloqueado {
		entrada.Disable()
	}

	periodo := widget.NewEntry()
	periodo.SetPlaceHolder("Ex.: 8")
	if cfg.Period > 0 {
		periodo.SetText(strconv.FormatUint(uint64(cfg.Period), 10))
	}
	tratador := cfg.Handler
	arquivo := novoRotulo("Nenhum arquivo selecionado", fyne.TextStyle{})
	if len(tratador) > 0 {
		arquivo.SetText(fmt.Sprintf("Tratador carregado (%d palavras)", len(tratador)))
	}
	escolher := widget.NewButton("Escolher .hex", func() {
		d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
			if err != nil {
				dialog.ShowError(err, u.Window)
				return
			}
			if r == nil {
				return
			}
			defer r.Close()
			palavras, err := loader.LerHex(r)
			if err != nil {
				dialog.ShowError(err, u.Window)
				return
			}
			tratador = palavras
			arquivo.SetText(r.URI().Name())
		}, u.Window)
		d.SetTitleText("Selecionar tratador")
		d.SetFilter(storage.NewExtensionFileFilter([]string{".hex"}))
		d.Show()
	})
	ativar := widget.NewCheck("Ativar", func(ligado bool) {
		if ligado && !bloqueado {
			periodo.Enable()
			escolher.Enable()
		} else {
			periodo.Disable()
			escolher.Disable()
		}
	})
	ativar.SetChecked(cfg.Period > 0)
	ativar.OnChanged(ativar.Checked)
	if bloqueado {
		ativar.Disable()
	}

	execucao := painelConfig(tituloConfig("Execução"), container.NewVBox(widget.NewLabel("Limite de passos"), limite, notaConfig("De 1 a 1.000.000 passos.")))
	entradaES := painelConfig(tituloConfig("Entrada (E/S)"), container.NewVBox(widget.NewLabel("Texto inicial"), entrada, notaConfig("Apenas caracteres ASCII.")))
	linhaSuperior := container.NewGridWithColumns(2, execucao, entradaES)

	intervalo := container.NewGridWrap(fyne.NewSize(178, 36), periodo)
	campoTratador := container.NewBorder(nil, nil, escolher, nil, arquivo)
	camposTimer := container.NewBorder(nil, nil,
		container.NewVBox(widget.NewLabel("Intervalo em instruções"), intervalo),
		nil, container.NewVBox(widget.NewLabel("Tratador de interrupção"), campoTratador))
	tituloTimer := container.NewBorder(nil, nil, tituloConfig("Temporizador"), ativar)
	temporizador := painelConfig(tituloTimer, container.NewVBox(camposTimer,
		notaConfig("Até 1.024 palavras · vetor 0x0007f000 · retorno por SW em 0x0009fc0c")))

	conteudo := container.NewVBox(linhaSuperior, temporizador)
	if bloqueado {
		aviso := widget.NewLabel("Reinicie a execução para editar a entrada ou o temporizador.")
		aviso.Wrapping = fyne.TextWrapWord
		conteudo.Add(aviso)
	}

	d := dialog.NewCustomWithoutButtons("Configurações de execução", conteudo, u.Window)
	aplicar := widget.NewButton("Aplicar", func() {
		novoLimite, err := strconv.Atoi(strings.TrimSpace(limite.Text))
		if err != nil || novoLimite < 1 || novoLimite > 1000000 {
			dialog.ShowError(fmt.Errorf("informe um limite entre 1 e 1.000.000 passos"), u.Window)
			return
		}

		if bloqueado {
			err = u.Engine.DefinirLimite(novoLimite)
		} else {
			candidato := cfg
			candidato.Input = entrada.Text
			candidato.Limit = novoLimite
			candidato.Period, candidato.Handler = 0, nil
			if ativar.Checked {
				n, parseErr := strconv.ParseUint(strings.TrimSpace(periodo.Text), 10, 32)
				if parseErr != nil || n == 0 {
					dialog.ShowError(fmt.Errorf("informe um intervalo positivo para o temporizador"), u.Window)
					return
				}
				if len(tratador) == 0 {
					dialog.ShowError(fmt.Errorf("selecione um arquivo .hex para o tratador"), u.Window)
					return
				}
				candidato.Period, candidato.Handler = uint32(n), tratador
			}
			err = u.Engine.Carregar(candidato)
		}
		if err != nil {
			dialog.ShowError(err, u.Window)
			return
		}
		u.seenFault = ""
		u.Atualizar()
		d.Hide()
	})
	aplicar.Importance = widget.HighImportance
	d.SetButtons([]fyne.CanvasObject{widget.NewButton("Cancelar", d.Hide), aplicar})
	d.Resize(fyne.NewSize(600, d.MinSize().Height))
	d.Show()
}

func tituloConfig(texto string) *widget.Label {
	return widget.NewLabelWithStyle(texto, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func notaConfig(texto string) *widget.Label {
	r := widget.NewLabel(texto)
	r.SizeName = theme.SizeNameCaptionText
	r.Importance = widget.LowImportance
	r.Wrapping = fyne.TextWrapWord
	return r
}

func painelConfig(titulo, conteudo fyne.CanvasObject) fyne.CanvasObject {
	fundo := canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	fundo.CornerRadius = 8
	fundo.StrokeColor = theme.Color(theme.ColorNameSeparator)
	fundo.StrokeWidth = 1
	return container.NewStack(fundo, container.NewPadded(container.NewVBox(titulo, widget.NewSeparator(), conteudo)))
}
