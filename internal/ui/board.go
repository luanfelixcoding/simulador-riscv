package desktop

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"simriscv/internal/visual"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const (
	boardWidth     = 2010
	boardHeight    = 1450
	boardMinHeight = 725
	boardMinWidth  = boardMinHeight * float32(boardWidth) / boardHeight
	wireWidth      = 4
	packetWidth    = 248
	packetHeight   = 92
)

type placed struct {
	object                    fyne.CanvasObject
	bounds                    boardBox
	field, text               string
	textInk, fill, stroke     color.NRGBA
	font, radius, strokeWidth float32
}

type placedLine struct {
	object   *canvas.Line
	from, to visual.Point
	width    float32
	ink      color.NRGBA
}

type joint struct {
	circle      *canvas.Circle
	point       visual.Point
	minDiameter float32
}
type wireLayer struct {
	id      string
	objects []fyne.CanvasObject
}
type Board struct {
	widget.BaseWidget
	Engine  *visual.Engine
	Zoom    float32
	Decimal bool
	OnPan   func(fyne.Delta)
	rotas   []boardRoute
	escuro  bool
}

func NovoQuadro(e *visual.Engine) *Board {
	b := &Board{Engine: e, Zoom: 1, rotas: rotasQuadro(layoutPadraoQuadro())}
	b.ExtendBaseWidget(b)
	return b
}
func (b *Board) DefinirZoom(z float32) { b.Zoom = fyne.Max(.5, fyne.Min(3, z)); b.Refresh() }
func (b *Board) Dragged(e *fyne.DragEvent) {
	if b.OnPan != nil {
		b.OnPan(e.Dragged)
	}
}
func (b *Board) DragEnd() {}
func (b *Board) CreateRenderer() fyne.WidgetRenderer {
	r := &boardRenderer{
		board:  b,
		rects:  make(map[string]*canvas.Rectangle),
		nodes:  make(map[string]*canvas.Rectangle),
		links:  make(map[string][]*canvas.Line),
		joints: make(map[string][]joint),
		routes: make(map[string]visual.Route),
		stamp:  math.MaxUint64,
	}
	layout := layoutPadraoQuadro()
	routes := b.rotas
	r.desenharFundo()
	r.desenharRotas(routes)
	r.desenharComponentes(layout)
	r.desenharPortas(routes)

	r.ring = canvas.NewCircle(color.Transparent)
	r.ring.StrokeWidth = 3
	r.dot = canvas.NewCircle(corHexadecimal("#2563eb"))
	r.packetBody = canvas.NewRectangle(corHexadecimal("#142d4c"))
	r.packetBody.CornerRadius = 9
	r.packetBody.StrokeWidth = 3
	r.packetHead = canvas.NewRectangle(corHexadecimal("#174dba"))
	r.packetHead.CornerRadius = 7
	r.packetKind = canvas.NewText("", color.White)
	r.packetKind.Alignment = fyne.TextAlignCenter
	r.packetKind.TextStyle.Bold = true
	r.packetValue = canvas.NewText("", color.White)
	r.packetValue.Alignment = fyne.TextAlignCenter
	r.packetValue.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}
	r.packetDetail = canvas.NewText("", corHexadecimal("#e4edff"))
	r.packetDetail.Alignment = fyne.TextAlignCenter
	r.packetDetail.TextStyle.Monospace = true
	r.packet = container.NewWithoutLayout(r.packetBody, r.packetHead, r.packetKind, r.packetValue, r.packetDetail)
	r.objects = append(r.objects, r.ring, r.dot, r.packet)
	r.packet.Hide()
	r.dot.Hide()
	r.ring.Hide()
	return r
}

type boardRenderer struct {
	board                                 *Board
	objects                               []fyne.CanvasObject
	placed                                []placed
	lines                                 []placedLine
	rects                                 map[string]*canvas.Rectangle
	nodes                                 map[string]*canvas.Rectangle
	links                                 map[string][]*canvas.Line
	joints                                map[string][]joint
	routes                                map[string]visual.Route
	wires                                 []wireLayer
	wireStart                             int
	scale, offX, offY                     float32
	stamp                                 uint64
	decimal                               bool
	escuro                                bool
	step, arrivals                        int
	stage                                 visual.Stage
	fields                                map[string]string
	changedFields                         map[string]bool
	force                                 bool
	lastRoute                             string
	packet                                *fyne.Container
	packetBody, packetHead                *canvas.Rectangle
	packetKind, packetValue, packetDetail *canvas.Text
	dot, ring                             *canvas.Circle
}

func (r *boardRenderer) adicionar(p placed) {
	r.objects = append(r.objects, p.object)
	r.placed = append(r.placed, p)
}

func (r *boardRenderer) adicionarLinha(from, to visual.Point, stroke string, width float32) *canvas.Line {
	ink := corHexadecimal(stroke)
	line := canvas.NewLine(ink)
	r.objects = append(r.objects, line)
	r.lines = append(r.lines, placedLine{line, from, to, width, ink})
	return line
}

func (r *boardRenderer) desenharRotas(routes []boardRoute) {
	r.wireStart = len(r.objects)
	for _, route := range routes {
		start := len(r.objects)
		path := route.trajeto()
		r.routes[route.id] = visual.NovaRota(route.id, route.kind, path)
		if len(path) < 2 {
			continue
		}
		stroke := corLinha(route.kind)
		for i := 1; i < len(path); i++ {
			line := r.adicionarLinha(path[i-1], path[i], stroke, wireWidth)
			r.links[route.id] = append(r.links[route.id], line)
		}
		if !route.to.junction {
			end, prev := path[len(path)-1], path[len(path)-2]
			r.adicionarSeta(route.id, stroke, prev, end)
		}
		// Round joints cover antialiasing gaps between consecutive segments.
		for _, p := range path[1 : len(path)-1] {
			r.adicionarJuncao(route.id, stroke, p, 0)
		}
		if route.to.junction {
			r.adicionarJuncao(route.id, stroke, route.to.Point, 11)
		}
		r.wires = append(r.wires, wireLayer{route.id, append([]fyne.CanvasObject(nil), r.objects[start:]...)})
	}
}

func (r *boardRenderer) adicionarSeta(id, stroke string, prev, end visual.Point) {
	angle := math.Atan2(end.Y-prev.Y, end.X-prev.X)
	// Leave the tip outside the port, which is drawn on top of the path.
	tip := visual.Point{X: end.X - 6*math.Cos(angle), Y: end.Y - 6*math.Sin(angle)}
	for _, offset := range []float64{-.49, .49} {
		base := visual.Point{X: tip.X - 19*math.Cos(angle+offset), Y: tip.Y - 19*math.Sin(angle+offset)}
		line := r.adicionarLinha(tip, base, stroke, wireWidth)
		r.links[id] = append(r.links[id], line)
	}
}

func (r *boardRenderer) adicionarJuncao(id, stroke string, p visual.Point, minDiameter float32) {
	c := canvas.NewCircle(corHexadecimal(stroke))
	r.objects = append(r.objects, c)
	r.joints[id] = append(r.joints[id], joint{c, p, minDiameter})
}

func (r *boardRenderer) MinSize() fyne.Size {
	return fyne.NewSize(boardMinWidth*r.board.Zoom, boardMinHeight*r.board.Zoom)
}
func (r *boardRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *boardRenderer) Destroy()                     {}
func (r *boardRenderer) ponto(x, y float32) fyne.Position {
	return fyne.NewPos(r.offX+x*r.scale, r.offY+y*r.scale)
}
func (r *boardRenderer) Layout(size fyne.Size) {
	r.scale = fyne.Min(size.Width/boardWidth, size.Height/boardHeight)
	if r.scale <= 0 {
		r.scale = 1
	}
	r.offX = (size.Width - boardWidth*r.scale) / 2
	r.offY = (size.Height - boardHeight*r.scale) / 2
	for _, line := range r.lines {
		line.object.Position1 = r.ponto(float32(line.from.X), float32(line.from.Y))
		line.object.Position2 = r.ponto(float32(line.to.X), float32(line.to.Y))
		line.object.StrokeWidth = line.width * r.scale
		line.object.Refresh()
	}
	for _, p := range r.placed {
		b := p.bounds
		p.object.Move(r.ponto(b.x, b.y))
		p.object.Resize(fyne.NewSize(b.w*r.scale, b.h*r.scale))
		switch o := p.object.(type) {
		case *canvas.Text:
			o.TextSize = p.font * r.scale
			if p.field == "" {
				o.Text = ajustarTexto(p.text, b.w, p.font, o.TextStyle)
			}
			o.Refresh()
		case *canvas.Rectangle:
			o.CornerRadius = p.radius * r.scale
			o.StrokeWidth = p.strokeWidth * r.scale
			o.Refresh()
		case *canvas.Circle:
			o.StrokeWidth = p.strokeWidth * r.scale
			o.Refresh()
		}
	}
	s := r.scale
	r.packet.Resize(fyne.NewSize(packetWidth*s, packetHeight*s))
	r.packetBody.Resize(fyne.NewSize(packetWidth*s, packetHeight*s))
	r.packetBody.CornerRadius = 9 * s
	r.packetBody.StrokeWidth = 3 * s
	r.packetHead.Move(fyne.NewPos(2*s, 2*s))
	r.packetHead.Resize(fyne.NewSize(244*s, 28*s))
	r.packetHead.CornerRadius = 7 * s
	for _, x := range []struct {
		t          *canvas.Text
		y, h, font float32
	}{{r.packetKind, 2, 28, 18}, {r.packetValue, 28, 35, 26}, {r.packetDetail, 63, 27, 18}} {
		x.t.Move(fyne.NewPos(8*s, x.y*s))
		x.t.Resize(fyne.NewSize(232*s, x.h*s))
		x.t.TextSize = x.font * s
		x.t.Refresh()
	}
	r.dot.Resize(fyne.NewSize(20*s, 20*s))
	r.ring.Resize(fyne.NewSize(34*s, 34*s))
	r.ring.StrokeWidth = 3 * s
	r.force = true
	r.Refresh()
}
func (r *boardRenderer) Refresh() {
	e := r.board.Engine
	if e == nil {
		return
	}
	if r.escuro != r.board.escuro {
		r.escuro = r.board.escuro
		r.atualizarPaleta()
		r.force = true
	}
	arrivals := e.ContarSinaisRecebidos()
	if r.force || e.Revision != r.stamp || r.board.Decimal != r.decimal || arrivals != r.arrivals {
		fields := e.Campos(r.board.Decimal)
		r.atualizarCampos(e, fields)
		r.arrivals = arrivals
		state := e.EstadoVisivel()
		for i := 0; i < 6; i++ {
			if b := r.rects[fmt.Sprintf("rambg%d", i)]; b != nil {
				a, _ := strconv.ParseUint(fields[fmt.Sprintf("ramaddr%d", i)], 16, 32)
				b.FillColor = r.board.corTemaQuadro(corHexadecimal("white"))
				if uint32(a) == state.PC && !state.Concluida {
					b.FillColor = r.board.corTemaQuadro(corHexadecimal("#e9f1ff"))
				}
				b.Refresh()
			}
		}
		active := map[string]bool{}
		switch e.Stage {
		case visual.Fetch:
			active = conjuntoDeChaves("pc", "ram", "ir", "bus")
		case visual.Decode:
			active = conjuntoDeChaves("ir", "control", "regs")
		case visual.Execute:
			active = conjuntoDeChaves("regs", "alu")
			if e.Current != nil && e.Current.EhDesvio() {
				active = conjuntoDeChaves("regs", "cmp")
			}
		case visual.Memory:
			active = conjuntoDeChaves("bus")
			if e.Current != nil {
				a := e.Current.Result.EnderecoEfetivo
				active["ram"] = a < 0x80000
				active["vram"] = a >= 0x80000 && a < 0x90000
				active["io"] = a >= 0x90000
			}
		case visual.Writeback:
			active = conjuntoDeChaves("pc", "next")
			if e.Current != nil && e.Current.Result.EscreveRegistrador {
				active["write"] = true
				active["regs"] = true
			}
		case visual.Interrupt:
			active = conjuntoDeChaves("timer", "context", "pc", "control")
		}
		for id, n := range r.nodes {
			n.StrokeColor = r.board.corTemaQuadro(corHexadecimal("#65778e"))
			n.StrokeWidth = 2.4 * r.scale
			n.FillColor = r.board.corTemaQuadro(corHexadecimal("white"))
			if active[id] {
				n.StrokeColor = r.board.corTemaQuadro(corHexadecimal("#2563eb"))
				n.StrokeWidth = 3.2 * r.scale
				n.FillColor = r.board.corTemaQuadro(corHexadecimal("#fbfdff"))
			}
			n.Refresh()
		}
		r.stamp = e.Revision
		r.decimal = r.board.Decimal
		r.force = true
	}
	p, show := e.PacoteAtual()
	routeKey := ""
	if show {
		routeKey = p.Route
	}
	if r.force || routeKey != r.lastRoute {
		active := map[string]bool{}
		for _, id := range e.Rotas() {
			active[id] = true
		}
		// Routes can share a bus segment. Draw the animated route last so
		// the other routes cannot cover its highlight.
		index := r.wireStart
		for level := 0; level < 3; level++ {
			for _, wire := range r.wires {
				priority := 0
				if wire.id == routeKey {
					priority = 2
				} else if active[wire.id] {
					priority = 1
				}
				if priority == level {
					index += copy(r.objects[index:], wire.objects)
				}
			}
		}
		for id, lines := range r.links {
			kind := r.routes[id].Kind
			c := corHexadecimal(corLinha(kind))
			width := float32(wireWidth)
			if active[id] {
				c = corRota(kind)
				width = 5.5
			}
			if routeKey == id {
				c = corRota(kind)
				width = 7
			}
			c = r.board.corTemaQuadro(c)
			for _, l := range lines {
				l.StrokeColor = c
				l.StrokeWidth = width * r.scale
				l.Refresh()
			}
			for _, j := range r.joints[id] {
				diameter := fyne.Max(width, j.minDiameter)
				j.circle.FillColor = c
				j.circle.Move(r.ponto(float32(j.point.X)-diameter/2, float32(j.point.Y)-diameter/2))
				j.circle.Resize(fyne.NewSize(diameter*r.scale, diameter*r.scale))
				j.circle.Refresh()
			}
		}
		r.lastRoute = routeKey
		r.force = false
	}
	if !show {
		r.packet.Hide()
		r.dot.Hide()
		r.ring.Hide()
		canvas.Refresh(r.board)
		return
	}
	pos := r.routes[p.Route].PontoEm(p.Fraction)
	s := r.scale
	c := corPacote(p.Kind)
	r.dot.FillColor = aplicarOpacidade(c, p.Alpha)
	r.dot.Move(r.ponto(float32(pos.X)-10, float32(pos.Y)-10))
	r.dot.Show()
	r.dot.Refresh()
	r.ring.StrokeColor = aplicarOpacidade(c, p.Alpha*.5)
	r.ring.Move(r.ponto(float32(pos.X)-17, float32(pos.Y)-17))
	r.ring.Show()
	r.ring.Refresh()
	r.packetBody.FillColor = aplicarOpacidade(corHexadecimal("#142d4c"), p.Alpha)
	r.packetBody.StrokeColor = aplicarOpacidade(c, p.Alpha)
	r.packetHead.FillColor = aplicarOpacidade(c, p.Alpha)
	r.packetKind.Color = aplicarOpacidade(color.White, p.Alpha)
	r.packetValue.Color = aplicarOpacidade(color.White, p.Alpha)
	r.packetDetail.Color = aplicarOpacidade(corHexadecimal("#e4edff"), p.Alpha)
	r.packetKind.Text = p.Kind
	r.packetValue.Text = p.Value
	r.packetDetail.Text = ajustarTexto(p.Detail, 232, 18, fyne.TextStyle{Monospace: true})
	x := math.Min(boardWidth-packetWidth-16, math.Max(16, pos.X-packetWidth/2))
	y := math.Min(boardHeight-packetHeight-10, math.Max(8, pos.Y-packetHeight-14))
	r.packet.Move(r.ponto(float32(x), float32(y)))
	r.packet.Resize(fyne.NewSize(packetWidth*s, packetHeight*s))
	r.packet.Show()
	r.packet.Refresh()
	canvas.Refresh(r.board)
}
func (r *boardRenderer) atualizarPaleta() {
	cor := r.board.corTemaQuadro
	for _, p := range r.placed {
		switch o := p.object.(type) {
		case *canvas.Rectangle:
			o.FillColor, o.StrokeColor = cor(p.fill), cor(p.stroke)
			o.Refresh()
		case *canvas.Circle:
			o.FillColor, o.StrokeColor = cor(p.fill), cor(p.stroke)
			o.Refresh()
		case *canvas.Text:
			if p.field == "" {
				o.Color = cor(p.textInk)
				o.Refresh()
			}
		}
	}
	for _, linha := range r.lines {
		linha.object.StrokeColor = cor(linha.ink)
		linha.object.Refresh()
	}
}

func (r *boardRenderer) atualizarCampos(e *visual.Engine, fields map[string]string) {
	if r.step != e.Steps || r.stage != e.Stage {
		r.changedFields = nil
		r.step, r.stage = e.Steps, e.Stage
	}
	if e.Current != nil && r.fields != nil && r.board.Decimal == r.decimal {
		for key, value := range fields {
			if old, exists := r.fields[key]; exists && old != value {
				if r.changedFields == nil {
					r.changedFields = make(map[string]bool)
				}
				r.changedFields[key] = true
			}
		}
	}
	r.fields = fields
	for _, p := range r.placed {
		t, ok := p.object.(*canvas.Text)
		if !ok || p.field == "" {
			continue
		}
		value := ajustarTexto(fields[p.field], p.bounds.w, p.font, t.TextStyle)
		ink := p.textInk
		if r.changedFields[p.field] {
			ink = corHexadecimal("#924000")
		}
		ink = r.board.corTemaQuadro(ink)
		if t.Text != value || t.Color != ink {
			t.Text, t.Color = value, ink
			t.Refresh()
		}
	}
	for i := 0; i < 32; i++ {
		b := r.rects[fmt.Sprintf("regbg%d", i)]
		b.FillColor = r.board.corTemaQuadro(corHexadecimal("white"))
		if r.changedFields[fmt.Sprintf("r%d", i)] {
			b.FillColor = r.board.corTemaQuadro(corHexadecimal("#fff0cd"))
		}
		b.Refresh()
	}
}

func conjuntoDeChaves(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}
func corHexadecimal(s string) color.NRGBA {
	if s == "white" {
		return color.NRGBA{255, 255, 255, 255}
	}
	if s == "" || s == "none" {
		return color.NRGBA{}
	}
	s = strings.TrimPrefix(s, "#")
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return color.NRGBA{}
	}
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}
func aplicarOpacidade(c color.Color, a float64) color.NRGBA {
	v := color.NRGBAModel.Convert(c).(color.NRGBA)
	v.A = uint8(math.Max(0, math.Min(1, a)) * 255)
	return v
}
func corLinha(kind string) string {
	switch kind {
	case wireInterrupt:
		return "#935130"
	case wireData:
		return "#65497f"
	case wireControl:
		return "#1c5c4d"
	default:
		return "#455f89"
	}
}

func corRota(kind string) color.NRGBA {
	switch kind {
	case wireInterrupt:
		return corHexadecimal("#c2410c")
	case wireData:
		return corHexadecimal("#6d28d9")
	case wireControl:
		return corHexadecimal("#047568")
	default:
		return corHexadecimal("#1d4ed8")
	}
}

func corPacote(kind string) color.Color {
	if kind == "CONTEXTO" || kind == "INTERRUPÇÃO" {
		return corHexadecimal("#a53c12")
	}
	if kind == "CONTROLE" {
		return corHexadecimal("#874308")
	}
	if strings.Contains(kind, "DADO") || strings.Contains(kind, "OPERANDO") || kind == "INSTRUÇÃO" || kind == "RESULTADO" || kind == "IMEDIATO" {
		return corHexadecimal("#6024b5")
	}
	return corHexadecimal("#174dba")
}
func ajustarTexto(value string, width, size float32, style fyne.TextStyle) string {
	value = strings.ReplaceAll(strings.ReplaceAll(value, "\r", ""), "\n", " ↵ ")
	if fyne.MeasureText(value, size, style).Width <= width {
		return value
	}
	r := []rune(value)
	for len(r) > 0 && fyne.MeasureText(string(r)+"…", size, style).Width > width {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
