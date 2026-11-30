package desktop

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	fundoEscuro    = "#101a28"
	corBordaPainel = "#9fb7dc"
)

type temaEscuro struct{ fyne.Theme }

func (t temaEscuro) Color(nome fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch nome {
	case theme.ColorNameBackground:
		return corHexadecimal(fundoEscuro)
	case theme.ColorNameInputBackground, theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return corHexadecimal("#1a2a40")
	case theme.ColorNameForeground:
		return corHexadecimal("#e9f1ff")
	case theme.ColorNamePrimary:
		return corHexadecimal("#356be8")
	case theme.ColorNameButton:
		return corHexadecimal("#263a52")
	case theme.ColorNameDisabledButton:
		return corHexadecimal("#1d2c3e")
	case theme.ColorNameDisabled:
		return corHexadecimal("#8c9db3")
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return corHexadecimal("#476079")
	}
	return t.Theme.Color(nome, theme.VariantDark)
}

func (t temaEscuro) Icon(nome fyne.ThemeIconName) fyne.Resource {
	icone := t.Theme.Icon(nome)
	if nome == theme.IconNameArrowDropDown {
		return theme.NewColoredResource(icone, theme.ColorNamePrimary)
	}
	return icone
}

func temaSeletor(escuro bool) fyne.Theme {
	if escuro {
		return accentTheme{temaEscuro{theme.DarkTheme()}, corHexadecimal("#a8c8ff"), corHexadecimal("#e6efff"), corHexadecimal("#243c5c")}
	}
	return accentTheme{theme.LightTheme(), corHexadecimal("#173d78"), corHexadecimal("#173d78"), corHexadecimal("#e8efff")}
}

func (u *UI) controleTema(titulo *canvas.Text, seletor *container.ThemeOverride) fyne.CanvasObject {
	botao := widget.NewButton("Modo escuro", nil)
	botao.OnTapped = func() {
		escuro := !u.Board.escuro
		u.Board.escuro = escuro
		var tema fyne.Theme = desktopTheme{theme.LightTheme()}
		if escuro {
			tema = temaEscuro{theme.DarkTheme()}
			botao.SetText("Modo claro")
			titulo.Color = corHexadecimal("#e9f1ff")
			u.bordaCabecalho.StrokeWidth = 1
		} else {
			botao.SetText("Modo escuro")
			titulo.Color = corHexadecimal("#172c48")
			u.bordaCabecalho.StrokeWidth = 0
		}

		fyne.CurrentApp().Settings().SetTheme(tema)
		seletor.Theme = temaSeletor(escuro)
		seletor.Refresh()
		titulo.Refresh()
		u.bordaCabecalho.Refresh()
		u.transferMarker.FillColor = u.Board.corTemaQuadro(u.corMarcador)
		u.transferMarker.Refresh()
		u.Board.Refresh()
	}
	return container.NewGridWrap(fyne.NewSize(115, 36), botao)
}

// As cores-base permanecem as mesmas no modo claro. As rotas recebem
// tons mais luminosos no modo escuro, com a mesma cor na seta e no marcador.
var paletaEscuraQuadro = func() map[color.NRGBA]color.NRGBA {
	pares := map[string]string{
		"white":   fundoEscuro,
		"#fbfcfe": "#152238",
		"#fbfdff": "#1a3151",
		"#edf2f8": "#243850",
		"#f4faf7": "#14372f",
		"#dcece4": "#416b64",
		"#dbe4ed": "#324863",
		"#e5eaf1": "#344b65",
		"#65778e": "#647f9d",
		"#8296ae": "#afc1d9",
		"#1c2c42": "#e8f1ff",
		"#64748b": "#aabed6",
		"#e9f1ff": "#294870",
		"#fff0cd": "#543918",
		"#924000": "#ffd18a",
		"#2563eb": "#81adff",
		"#455f89": "#81a9e1",
		"#65497f": "#c3a2e8",
		"#1c5c4d": "#70c7af",
		"#935130": "#eba97b",
		"#1d4ed8": "#8ab8ff",
		"#6d28d9": "#ccaaff",
		"#047568": "#82e2c5",
		"#c2410c": "#ffb184",
	}
	cores := make(map[color.NRGBA]color.NRGBA, len(pares))
	for clara, escura := range pares {
		cores[corHexadecimal(clara)] = corHexadecimal(escura)
	}
	return cores
}()

func (b *Board) corTemaQuadro(clara color.NRGBA) color.NRGBA {
	if b.escuro {
		if escura, ok := paletaEscuraQuadro[clara]; ok {
			return escura
		}
	}
	return clara
}
