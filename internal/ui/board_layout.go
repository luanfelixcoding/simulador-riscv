package desktop

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"simriscv/internal/visual"
)

type boardBox struct {
	x, y, w, h float32
}

func (b boardBox) caixaInterna(x, y, w, h float32) boardBox {
	return boardBox{b.x + x, b.y + y, w, h}
}

func (b boardBox) linha(y float32) boardBox {
	return b.caixaInterna(16, y, b.w-32, 0)
}

func (b boardBox) esquerda(y float32) anchor { return porta(b.x, b.y+y) }
func (b boardBox) direita(y float32) anchor  { return porta(b.x+b.w, b.y+y) }
func (b boardBox) topo(x float32) anchor     { return porta(b.x+x, b.y) }
func (b boardBox) base(x float32) anchor     { return porta(b.x+x, b.y+b.h) }

func porta(x, y float32) anchor {
	return anchor{Point: visual.Point{X: float64(x), Y: float64(y)}}
}

type boardLayout struct {
	pc, ir, control, regs, alu, next, cmp, write boardBox
	ram, vram, io, bus, context, timer           boardBox
}

func layoutPadraoQuadro() boardLayout {
	return boardLayout{
		pc:      boardBox{78, 128, 270, 130},
		ir:      boardBox{420, 128, 330, 180},
		control: boardBox{945, 128, 270, 180},
		regs:    boardBox{78, 510, 370, 430},
		alu:     boardBox{570, 510, 260, 180},
		next:    boardBox{965, 510, 250, 160},
		cmp:     boardBox{570, 795, 260, 155},
		write:   boardBox{965, 795, 250, 155},
		ram:     boardBox{1595, 112, 370, 340},
		vram:    boardBox{1595, 612, 370, 200},
		io:      boardBox{1595, 932, 370, 210},
		bus:     boardBox{78, 1096, 1137, 112},
		context: boardBox{78, 1285, 470, 140},
		timer:   boardBox{735, 1285, 455, 140},
	}
}

type boardTextStyle struct {
	font, height float32
	color        string
	fyne.TextStyle
}

var (
	bodyText      = boardTextStyle{font: 18, height: 27, color: "#1c2c42"}
	mutedText     = boardTextStyle{font: 18, height: 27, color: "#64748b"}
	monoText      = boardTextStyle{font: 18, height: 27, color: "#1c2c42", TextStyle: fyne.TextStyle{Monospace: true}}
	mutedMonoText = boardTextStyle{font: 18, height: 27, color: "#64748b", TextStyle: fyne.TextStyle{Monospace: true}}
	valueText     = boardTextStyle{font: 23, height: 34.5, color: "#1c2c42", TextStyle: fyne.TextStyle{Bold: true, Monospace: true}}
	headingText   = boardTextStyle{font: 21, height: 31.5, color: "#1c2c42", TextStyle: fyne.TextStyle{Bold: true}}
)

func (r *boardRenderer) desenharFundo() {
	r.adicionarRetangulo(boardBox{0, 0, boardWidth, boardHeight}, "white", "", 0, 0)
	r.adicionarRetangulo(boardBox{62, 48, 1172, 976}, "#fbfcfe", "#dbe4ed", 18, 1.5)
	r.adicionarTexto(boardBox{x: 78, y: 11, w: 1000}, "", "CPU", headingText)
	r.adicionarTexto(boardBox{x: 1595, y: 14, w: 370}, "", "Memórias e periféricos", mutedText)
}

func (r *boardRenderer) desenharComponentes(l boardLayout) {
	r.adicionarTexto(boardBox{x: 410, y: 66, w: 230}, "", "Endereço da instrução", mutedText)
	r.adicionarTexto(boardBox{x: 631, y: 476, w: 100}, "", "Imediato", mutedText)
	r.adicionarTexto(boardBox{x: 469, y: 560, w: 90}, "", "Op. A", mutedText)
	r.adicionarTexto(boardBox{x: 469, y: 640, w: 90}, "", "Op. B", mutedText)
	r.adicionarTexto(boardBox{x: 845, y: 965, w: 210}, "", "Resultado para rd", mutedText)

	pcTitle := headingText
	pcTitle.font = 17
	r.adicionarComponente(l.pc, "pc", "Contador de programa (PC)", pcTitle)
	r.adicionarTexto(l.pc.linha(54), "pc", "0x00000000", valueText)
	r.adicionarTexto(l.pc.linha(90), "", "Endereço da instrução", mutedText)

	r.adicionarComponente(l.ir, "ir", "Instrução e decodificação", headingText)
	r.adicionarTexto(l.ir.linha(50), "ir", "—", valueText)
	r.adicionarTexto(l.ir.linha(87), "op", "Aguardando busca", bodyText)
	r.adicionarTexto(l.ir.linha(117), "fields", "rs1 —   rs2 —   rd —", monoText)
	r.adicionarTexto(l.ir.linha(146), "", "Imediato", mutedText)
	r.adicionarTexto(l.ir.caixaInterna(108, 146, l.ir.w-124, 0), "imm", "—", monoText)

	r.adicionarComponente(l.control, "control", "Unidade de controle", headingText)
	r.adicionarTexto(l.control.linha(55), "control-op", "opcode —   f3 —", monoText)
	r.adicionarTexto(l.control.linha(93), "control-action", "Selecionar operação", bodyText)
	r.adicionarTexto(l.control.linha(130), "control-reg", "Destino: —", bodyText)

	r.desenharRegistradores(l.regs)

	r.adicionarComponente(l.alu, "alu", "ULA", headingText)
	r.adicionarTexto(l.alu.linha(54), "alu-op", "—", bodyText)
	r.adicionarTexto(l.alu.linha(87), "", "A", mutedText)
	r.adicionarTexto(l.alu.caixaInterna(50, 87, 194, 0), "alu-a", "—", monoText)
	r.adicionarTexto(l.alu.linha(118), "", "B", mutedText)
	r.adicionarTexto(l.alu.caixaInterna(50, 118, 194, 0), "alu-b", "—", monoText)
	r.adicionarTexto(l.alu.linha(149), "", "R", mutedText)
	r.adicionarTexto(l.alu.caixaInterna(50, 149, 194, 0), "alu-r", "—", monoText)

	r.adicionarComponente(l.next, "next", "Próximo PC", headingText)
	r.adicionarTexto(l.next.linha(54), "", "PC + 4", mutedText)
	r.adicionarTexto(l.next.caixaInterna(96, 54, 118, 0), "pc-plus", "0x00000004", monoText)
	r.adicionarTexto(l.next.linha(88), "branch-choice", "Sequencial · PC + 4", bodyText)
	r.adicionarTexto(l.next.linha(119), "next", "0x00000004", valueText)

	r.adicionarComponente(l.cmp, "cmp", "Comparador", headingText)
	r.adicionarTexto(l.cmp.linha(49), "cmp-op", "Apenas desvios", bodyText)
	r.adicionarTexto(l.cmp.linha(76), "", "A", mutedText)
	r.adicionarTexto(l.cmp.caixaInterna(50, 76, 194, 0), "cmp-a", "—", monoText)
	r.adicionarTexto(l.cmp.linha(101), "", "B", mutedText)
	r.adicionarTexto(l.cmp.caixaInterna(50, 101, 194, 0), "cmp-b", "—", monoText)
	r.adicionarTexto(l.cmp.linha(128), "cmp-r", "Não selecionado", bodyText)

	r.adicionarComponente(l.write, "write", "Escrita em rd", headingText)
	r.adicionarTexto(l.write.linha(52), "write-reg", "Sem escrita em rd", bodyText)
	r.adicionarTexto(l.write.linha(84), "write-value", "—", valueText)
	r.adicionarTexto(l.write.linha(121), "", "ULA ou memória", mutedText)

	r.desenharRAM(l.ram)

	r.adicionarComponente(l.vram, "vram", "VRAM · 64 KiB", headingText)
	r.adicionarTexto(l.vram.linha(53), "", "00080000–0008ffff", mutedMonoText)
	r.adicionarRetangulo(l.vram.caixaInterna(16, 85, 338, 58), "#f4faf7", "#dcece4", 7, 0)
	r.adicionarTexto(l.vram.caixaInterna(32, 102, 322, 0), "vram-text", "Sem texto", valueText)
	r.adicionarTexto(l.vram.linha(160), "vram-word", "+0000  00000000", mutedMonoText)

	r.adicionarComponente(l.io, "io", "Entrada e saída (MMIO)", headingText)
	r.adicionarTexto(l.io.caixaInterna(16, 51, 162, 0), "io-input", "Entrada: vazia", bodyText)
	r.adicionarTexto(l.io.caixaInterna(190, 51, 164, 0), "io-output", "Saída: vazia", bodyText)
	r.adicionarTexto(l.io.linha(85), "io-status", "Estado: 2 · saída pronta", bodyText)
	r.adicionarTexto(l.io.linha(119), "", "9fc00 W  ·  9fc04 R", mutedMonoText)
	r.adicionarTexto(l.io.linha(149), "", "9fc08 R  ·  9fc0c retorno", mutedMonoText)
	r.adicionarTexto(l.io.linha(176), "", "Leitura de entrada consome um byte.", mutedText)

	r.desenharBarramento(l.bus)

	r.adicionarComponente(l.context, "context", "Contexto salvo", headingText)
	r.adicionarTexto(l.context.linha(52), "", "PC salvo", mutedText)
	r.adicionarTexto(l.context.caixaInterna(148, 52, 306, 0), "saved-pc", "—", monoText)
	r.adicionarTexto(l.context.linha(82), "saved-regs", "PC e x0–x31 salvos ao entrar", monoText)
	r.adicionarTexto(l.context.linha(110), "context-status", "Aguardando interrupção", bodyText)

	r.adicionarComponente(l.timer, "timer", "Temporizador", headingText)
	r.adicionarTexto(l.timer.linha(52), "timer-period", "Desativado neste exemplo", bodyText)
	r.adicionarTexto(l.timer.linha(80), "timer-count", "Sem interrupção gerada", bodyText)
	r.adicionarTexto(l.timer.linha(110), "timer-active", "Programa principal", bodyText)

	r.adicionarTexto(boardBox{x: 1595, y: 1179, w: 370}, "", "Endereços reservados", headingText)
	r.adicionarTexto(boardBox{x: 1595, y: 1216, w: 370}, "", "00090000–0009fbff reservado", mutedMonoText)
	r.adicionarTexto(boardBox{x: 1595, y: 1249, w: 370}, "", "0x0007f000 · início do tratador", mutedMonoText)
	r.adicionarTexto(boardBox{x: 1595, y: 1282, w: 370}, "ram-irq", "RAM[00000200] = 0", monoText)

	r.desenharLegendaLinhas()
}

func (r *boardRenderer) desenharLegendaLinhas() {
	estilo := boardTextStyle{font: 21, height: 30, TextStyle: fyne.TextStyle{Bold: true}}
	for _, item := range []struct {
		x, y        float64
		kind, label string
	}{
		{1283, 1190, wireAddress, "Endereço"},
		{1421, 1190, wireData, "Dados"},
		{1283, 1229, wireControl, "Controle"},
		{1421, 1229, wireInterrupt, "Interrupção"},
	} {
		stroke := corLinha(item.kind)
		r.adicionarLinha(visual.Point{X: item.x, Y: item.y}, visual.Point{X: item.x + 25, Y: item.y}, stroke, wireWidth)
		estilo.color = stroke
		r.adicionarTexto(boardBox{x: float32(item.x + 32), y: float32(item.y - 14), w: 142}, "", item.label, estilo)
	}
}

func (r *boardRenderer) desenharRegistradores(b boardBox) {
	r.adicionarComponente(b, "regs", "Registradores x0 a x31", headingText)
	for i := 0; i < 32; i++ {
		x, y := float32(8+(i/16)*179), float32(71+(i%16)*22)
		r.rects[fmt.Sprintf("regbg%d", i)] = r.adicionarRetangulo(b.caixaInterna(x, y, 175, 22), "white", "", 3, 0)
		r.adicionarTexto(b.caixaInterna(x+3, y, 172, 0), fmt.Sprintf("r%d", i), fmt.Sprintf("x%-2d 00000000", i), monoText)
	}
	r.adicionarTexto(b.linha(45), "", "x0 é sempre zero", mutedText)
}

func (r *boardRenderer) desenharRAM(b boardBox) {
	r.adicionarComponente(b, "ram", "RAM · 512 KiB", headingText)
	r.adicionarTexto(b.linha(52), "", "00000000–0007ffff", mutedMonoText)
	r.adicionarTexto(b.linha(84), "", "ENDEREÇO", mutedText)
	r.adicionarTexto(b.caixaInterna(198, 84, 156, 0), "", "PALAVRA", mutedText)
	for i := 0; i < 6; i++ {
		y := float32(112 + i*25)
		r.rects[fmt.Sprintf("rambg%d", i)] = r.adicionarRetangulo(b.caixaInterna(11, y, 346, 25), "white", "", 3, 0)
		r.adicionarTexto(b.caixaInterna(16, y+1, 170, 0), fmt.Sprintf("ramaddr%d", i), "00000000", monoText)
		r.adicionarTexto(b.caixaInterna(198, y+1, 156, 0), fmt.Sprintf("ramword%d", i), "00000000", monoText)
	}
	r.adicionarTexto(b.linha(275), "ram-data1", "00000100  00000000", monoText)
	r.adicionarTexto(b.linha(303), "ram-data2", "00000110  00000000", monoText)
}

func (r *boardRenderer) desenharBarramento(b boardBox) {
	r.adicionarComponente(b, "bus", "Barramento de 32 bits", headingText)
	r.adicionarTexto(b.caixaInterna(16, 53, 938, 0), "", "Endereço", mutedText)
	r.adicionarTexto(b.caixaInterna(16, 82, 238, 0), "bus-addr", "0x00000008", monoText)
	r.adicionarTexto(b.caixaInterna(270, 53, 684, 0), "", "Dados", mutedText)
	r.adicionarTexto(b.caixaInterna(270, 82, 238, 0), "bus-data", "0x002081b3", monoText)
	r.adicionarTexto(b.caixaInterna(524, 53, 430, 0), "", "Controle", mutedText)
	r.adicionarTexto(b.caixaInterna(524, 82, 200, 0), "bus-control", "Escrita", monoText)
	r.adicionarTexto(b.caixaInterna(745, 53, 209, 0), "", "Interrupção", mutedText)
	r.adicionarTexto(b.caixaInterna(745, 82, 212, 0), "bus-irq", "IRQ · inativa", monoText)
}

func (r *boardRenderer) adicionarComponente(b boardBox, id, title string, style boardTextStyle) {
	r.nodes[id] = r.adicionarRetangulo(b, "white", "#65778e", 11, 2.4)
	r.adicionarRetangulo(b.caixaInterna(1, 1, b.w-2, 42), "#edf2f8", "", 10, 0)
	r.adicionarLinha(b.esquerda(43).Point, b.direita(43).Point, "#e5eaf1", 1)
	r.adicionarTexto(b.linha(8), "", title, style)
}

func (r *boardRenderer) adicionarRetangulo(b boardBox, fill, stroke string, radius, width float32) *canvas.Rectangle {
	fundo, borda := corHexadecimal(fill), corHexadecimal(stroke)
	o := canvas.NewRectangle(fundo)
	o.StrokeColor = borda
	o.StrokeWidth = width
	o.CornerRadius = radius
	r.adicionar(placed{object: o, bounds: b, radius: radius, strokeWidth: width, fill: fundo, stroke: borda})
	return o
}

func (r *boardRenderer) adicionarTexto(b boardBox, field, value string, style boardTextStyle) {
	ink := corHexadecimal(style.color)
	o := canvas.NewText(value, ink)
	o.TextSize = style.font
	o.TextStyle = style.TextStyle
	b.h = style.height
	r.adicionar(placed{object: o, bounds: b, field: field, text: value, font: style.font, textInk: ink})
}

func (r *boardRenderer) desenharPortas(routes []boardRoute) {
	drawn := make(map[visual.Point]bool)
	for _, route := range routes {
		for _, end := range []anchor{route.from, route.to} {
			if end.junction || drawn[end.Point] {
				continue
			}
			fundo, borda := corHexadecimal("white"), corHexadecimal("#8296ae")
			circle := canvas.NewCircle(fundo)
			circle.StrokeColor = borda
			circle.StrokeWidth = 2
			b := boardBox{float32(end.X) - 4, float32(end.Y) - 4, 8, 8}
			r.adicionar(placed{object: circle, bounds: b, strokeWidth: 2, fill: fundo, stroke: borda})
			drawn[end.Point] = true
		}
	}
}
