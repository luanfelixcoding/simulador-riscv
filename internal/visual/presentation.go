package visual

import (
	"fmt"
	"math"
	"strings"

	isa "simriscv/internal/isa"
	maquina "simriscv/internal/machine"
)

func FormatarHexadecimal(v uint32) string { return fmt.Sprintf("0x%08x", v) }
func Suavizar(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * t * (t*(t*6-15) + 10)
}

// The signal reaches the port before its final fade-out.
const signalArrival = 0.90

type Packet struct {
	Route, Kind, From, To, Value, Detail string
	Local, Fraction, Alpha               float64
}

func (e *Engine) PacoteAtual() (Packet, bool) {
	r := e.Current
	routes := e.Rotas()
	if r == nil || len(routes) == 0 {
		return Packet{}, false
	}
	scaled := math.Min(e.Progress, .999999) * float64(len(routes))
	idx := int(scaled)
	local := scaled - float64(idx)
	p := e.montarPacote(r, routes[idx])
	p.Local = local
	p.Fraction = Suavizar(local / signalArrival)
	p.Alpha = 1
	if e.Playing {
		p.Alpha = Suavizar(local/.09) * Suavizar((1-local)/.12)
	}
	return p, true
}
func (e *Engine) montarPacote(r *Record, route string) Packet {
	i := r.Result.Instrucao
	regA := fmt.Sprintf("x%d", i.Fonte1)
	regB := fmt.Sprintf("x%d", i.Fonte2)
	rd := fmt.Sprintf("x%d", i.Destino)
	data := map[string][3]string{
		"pc_ram": {"ENDEREÇO", "PC", "RAM"}, "addr_ram": {"ENDEREÇO", "Barramento de endereços", "RAM"},
		"ram_data": {"DADO LIDO", "RAM", "Barramento de dados"}, "ram_ir": {"INSTRUÇÃO", "RAM", "Instrução e decodificação"},
		"ir_regs": {"DECODIFICAÇÃO", "Decodificador", "Registradores"}, "regs_alu": {"OPERANDO A", regA, "ULA"}, "regs_b_alu": {"OPERANDO B", regB, "ULA"}, "imm_alu": {"IMEDIATO", "Decodificador", "ULA"},
		"regs_cmp_a": {"OPERANDO A", regA, "Comparador"}, "regs_cmp_b": {"OPERANDO B", regB, "Comparador"}, "cmp_next": {"DECISÃO", "Comparador", "Próximo PC"},
		"alu_wb": {"RESULTADO", "ULA", "Escrita em rd"}, "wb_regs": {"RESULTADO", "Escrita em rd", rd}, "pc_next": {"PC SEQUENCIAL", "PC + 4", "Próximo PC"}, "next_pc": {"PRÓXIMO PC", "Próximo PC", "PC"},
		"alu_addr": {"ENDEREÇO", "ULA", "Barramento de endereços"}, "addr_vram": {"ENDEREÇO", "Barramento de endereços", "VRAM"}, "addr_io": {"ENDEREÇO", "Barramento de endereços", "E/S"},
		"cpu_data": {"DADO A ESCREVER", regB, "Barramento de dados"}, "data_ram": {"DADO A ESCREVER", "Barramento de dados", "RAM"}, "data_vram": {"DADO A ESCREVER", "Barramento de dados", "VRAM"}, "data_io": {"DADO A ESCREVER", "Barramento de dados", "E/S"},
		"vram_data": {"DADO LIDO", "VRAM", "Barramento de dados"}, "io_data": {"DADO LIDO", "E/S", "Barramento de dados"}, "data_wb": {"DADO LIDO", "Barramento de dados", "Escrita em rd"},
		"ctrl_ram": {"CONTROLE", "Unidade de controle", "RAM"}, "ctrl_vram": {"CONTROLE", "Unidade de controle", "VRAM"}, "ctrl_io": {"CONTROLE", "Unidade de controle", "E/S"},
		"timer_irq": {"INTERRUPÇÃO", "Temporizador", "Controle"}, "irq_control": {"INTERRUPÇÃO", "Controle", "Próximo PC"}, "save_context": {"CONTEXTO", "CPU", "Contexto salvo"}, "restore_context": {"CONTEXTO", "Contexto salvo", "CPU"},
	}
	d := data[route]
	p := Packet{Route: route, Kind: d[0], From: d[1], To: d[2], Detail: "32 bits"}
	formatarDecimal := func(v uint32) string { return fmt.Sprintf("decimal %d", int32(v)) }
	switch route {
	case "pc_ram":
		p.Value = FormatarHexadecimal(r.Result.PC)
	case "ram_ir":
		p.Value = FormatarHexadecimal(r.Result.Palavra)
		p.Detail = strings.ReplaceAll(i.FormatarInstrucao(), ", ", ",")
	case "ir_regs":
		p.Value = regA
		if i.CodigoOperacao == 0x33 || i.CodigoOperacao == 0x0b || i.CodigoOperacao == 0x23 || i.CodigoOperacao == 0x63 {
			p.Value += " / " + regB
		}
		p.Detail = "Destino " + rd + " · " + string(i.Operacao)
		if r.EhDesvio() || i.Operacao == isa.SW {
			p.Detail = "Sem escrita em rd"
		}
	case "regs_alu", "regs_cmp_a":
		p.Value = FormatarHexadecimal(r.OperandoA())
		p.Detail = formatarDecimal(r.OperandoA())
	case "regs_b_alu", "regs_cmp_b":
		p.Value = FormatarHexadecimal(r.OperandoB())
		p.Detail = formatarDecimal(r.OperandoB())
	case "imm_alu":
		p.Value = FormatarHexadecimal(uint32(r.Imediato()))
		p.Detail = fmt.Sprintf("Imediato: %d", r.Imediato())
	case "alu_wb", "wb_regs", "ram_data", "vram_data", "io_data", "data_wb":
		p.Value = FormatarHexadecimal(r.Result.Valor)
		p.Detail = formatarDecimal(r.Result.Valor)
	case "alu_addr", "addr_ram", "addr_vram", "addr_io":
		p.Value = FormatarHexadecimal(r.Result.EnderecoEfetivo)
	case "cpu_data", "data_ram", "data_vram", "data_io":
		p.Value = FormatarHexadecimal(r.OperandoB())
		p.Detail = formatarDecimal(r.OperandoB())
	case "pc_next":
		p.Value = FormatarHexadecimal(r.Result.PC + 4)
		p.Detail = "Avanço sequencial"
	case "next_pc":
		p.Value = FormatarHexadecimal(r.Result.PCSemInterrupcao)
		if e.Stage == Interrupt {
			p.Value = FormatarHexadecimal(r.After.PC)
		}
	case "cmp_next":
		p.Value = "NÃO"
		p.Detail = "Mantém PC + 4"
		if r.Result.DesvioTomado {
			p.Value = "SIM"
			p.Detail = FormatarHexadecimal(r.Result.PCSemInterrupcao)
		}
	case "ctrl_ram", "ctrl_vram", "ctrl_io":
		p.Value = "LEITURA"
		if i.Operacao == isa.SW {
			p.Value = "ESCRITA"
		}
	case "timer_irq":
		p.Value = "IRQ"
		p.Detail = fmt.Sprintf("Após %d instruções", e.Config.Period)
	case "irq_control":
		p.Value = FormatarHexadecimal(r.After.PC)
		p.Detail = "Entrar no tratador"
		if r.IRQEvent == "return" {
			p.Detail = "Retomar programa"
		}
	case "save_context", "restore_context":
		p.Value = FormatarHexadecimal(r.After.Interrupcao.PCSalvo)
		p.Detail = "PC + x0–x31"
	}
	return p
}

type signalArrivals struct {
	stage  Stage
	routes []string
	count  int
}

func (e *Engine) calcularChegadas() signalArrivals {
	routes := e.Rotas()
	count := int(math.Max(0, math.Floor(e.Progress*float64(len(routes))+(1-signalArrival)+1e-9)))
	return signalArrivals{stage: e.Stage, routes: routes, count: min(count, len(routes))}
}

func (e *Engine) ContarSinaisRecebidos() int {
	return e.calcularChegadas().count
}

func (a signalArrivals) chegou(stage Stage, route string) bool {
	if a.stage != stage {
		return a.stage == Idle || a.stage > stage
	}
	for _, id := range a.routes[:a.count] {
		if id == route {
			return true
		}
	}
	return false
}

// Campos reúne os valores já disponíveis em cada bloco do quadro.
func (e *Engine) Campos(decimal bool) map[string]string {
	arrivals := e.calcularChegadas()
	s := e.montarEstadoVisivel(arrivals)
	r := e.RegistroAtual()
	f := map[string]string{}
	f["pc"] = FormatarHexadecimal(s.PC)
	f["pc-plus"] = "—"
	f["next"] = "—"
	f["branch-choice"] = "Aguardando decisão"
	for _, k := range []string{"ir", "imm", "alu-op", "alu-a", "alu-b", "alu-r", "cmp-a", "cmp-b", "write-value", "saved-pc"} {
		f[k] = "—"
	}
	f["op"] = "Aguardando busca"
	f["fields"] = "rs1 —   rs2 —   rd —"
	f["control-op"] = "opcode —   f3 —"
	f["control-action"] = "Selecionar operação"
	f["control-reg"] = "Destino: —"
	f["cmp-op"] = "Apenas desvios"
	f["cmp-r"] = "Não selecionado"
	f["write-reg"] = "Sem escrita em rd"
	if r != nil {
		e.preencherCamposInstrucao(f, r, arrivals)
	}
	if e.Concluido() {
		f["next"] = "Fim do programa"
	}
	for i, v := range s.Registradores {
		if decimal {
			f[fmt.Sprintf("r%d", i)] = fmt.Sprintf("x%-3d%d", i, int32(v))
		} else {
			f[fmt.Sprintf("r%d", i)] = fmt.Sprintf("x%-3d%08x", i, v)
		}
	}
	base := s.PC
	if base >= maquina.VetorInterrupcao && s.Interrupcao.Ativo {
		base = maquina.VetorInterrupcao
	} else {
		if base >= s.BytesPrograma && s.BytesPrograma >= 4 {
			base = s.BytesPrograma - 4
		}
		if base >= 8 {
			base -= 8
		} else {
			base = 0
		}
	}
	for i := 0; i < 6; i++ {
		a := base + uint32(i*4)
		v, _ := s.LerPalavra(a)
		f[fmt.Sprintf("ramaddr%d", i)] = fmt.Sprintf("%08x", a)
		f[fmt.Sprintf("ramword%d", i)] = fmt.Sprintf("%08x", v)
	}
	refs := [2]uint32{0x100, 0x110}
	if strings.Contains(e.Config.Name, "teste-todas") {
		refs = [2]uint32{0x400, 0x404}
	}
	for i, a := range refs {
		v, _ := s.LerPalavra(a)
		f[fmt.Sprintf("ram-data%d", i+1)] = fmt.Sprintf("%08x  %08x", a, v)
	}
	v, _ := s.LerPalavra(0x200)
	f["ram-irq"] = fmt.Sprintf("RAM[00000200] = %d", v)
	f["vram-text"] = strings.TrimSpace(s.TextoVRAM)
	if f["vram-text"] == "" {
		f["vram-text"] = "Sem texto"
	}
	v, _ = s.LerPalavra(maquina.InicioVRAM)
	f["vram-word"] = fmt.Sprintf("+0000  %08x", v)
	f["io-input"] = "Entrada: " + s.Entrada
	if s.Entrada == "" {
		f["io-input"] = "Entrada: vazia"
	}
	f["io-output"] = "Saída: " + s.Saida
	if s.Saida == "" {
		f["io-output"] = "Saída: vazia"
	}
	v, _ = s.LerPalavra(maquina.PortaEstado)
	f["io-status"] = fmt.Sprintf("Estado: %d · saída pronta", v)
	f["timer-period"] = "Desativado neste exemplo"
	f["timer-count"] = "Sem interrupção gerada"
	f["timer-active"] = "Programa principal"
	if s.Interrupcao.Periodo > 0 {
		f["timer-period"] = fmt.Sprintf("A cada %d instruções principais", s.Interrupcao.Periodo)
		f["timer-count"] = fmt.Sprintf("%d entrada(s) · contador %d/%d", s.Interrupcao.Atendidas, s.Interrupcao.Contagem, s.Interrupcao.Periodo)
	}
	f["saved-regs"] = "PC e x0–x31 salvos ao entrar"
	f["context-status"] = "Aguardando interrupção"
	if s.Interrupcao.Atendidas > 0 {
		f["saved-pc"] = FormatarHexadecimal(s.Interrupcao.PCSalvo)
		f["saved-regs"] = fmt.Sprintf("x1 %08x  x2 %08x", s.Interrupcao.RegistradoresSalvos[1], s.Interrupcao.RegistradoresSalvos[2])
		f["context-status"] = "Contexto restaurado ao retornar"
	}
	if s.Interrupcao.Ativo {
		f["timer-active"] = "TRATADOR ATIVO"
		f["context-status"] = "Contexto preservado · retorno MMIO"
	}
	bus := s.Barramento
	f["bus-addr"] = FormatarHexadecimal(bus.Endereco)
	f["bus-data"] = FormatarHexadecimal(bus.Dados)
	if e.Current != nil {
		if e.Stage == Fetch && arrivals.chegou(Fetch, "pc_ram") && !arrivals.chegou(Fetch, "ram_ir") {
			f["bus-data"] = "—"
		}
		if e.Stage == Memory && arrivals.chegou(Memory, "addr_"+r.regiaoMemoria()) && !arrivals.chegou(Memory, r.rotaDadosMemoria()) {
			f["bus-data"] = "—"
		}
	}
	f["bus-control"] = "Leitura"
	if bus.Controle == maquina.Escrita {
		f["bus-control"] = "Escrita"
	}
	f["bus-irq"] = "IRQ · inativa"
	if s.Interrupcao.Ativo {
		f["bus-irq"] = "IRQ · atendimento"
	}
	return f
}

func (e *Engine) preencherCamposInstrucao(f map[string]string, r *Record, arrivals signalArrivals) {
	i := r.Result.Instrucao
	if arrivals.chegou(Fetch, "ram_ir") {
		f["ir"] = FormatarHexadecimal(r.Result.Palavra)
		f["op"] = "Aguardando decodificação"
	}
	if arrivals.chegou(Decode, "ir_regs") {
		f["op"] = string(i.Operacao)
		rs2, rd := "—", "—"
		if i.CodigoOperacao == 0x33 || i.CodigoOperacao == 0x0b || i.Operacao == isa.SW || r.EhDesvio() {
			rs2 = fmt.Sprintf("x%d", i.Fonte2)
		}
		if r.TemResultado() {
			rd = fmt.Sprintf("x%d", i.Destino)
		}
		f["fields"] = fmt.Sprintf("rs1 x%d  rs2 %s  rd %s", i.Fonte1, rs2, rd)
		if i.CodigoOperacao == 0x13 || r.AcessaMemoria() || r.EhDesvio() {
			f["imm"] = fmt.Sprint(r.Imediato())
		}
		f["control-op"] = fmt.Sprintf("opcode 0x%x  f3 %d", i.CodigoOperacao, i.Funcao3)
		f["control-reg"] = "Destino: " + rd
		switch {
		case r.EhDesvio():
			f["control-action"] = "Comparar + selecionar PC"
		case i.Operacao == isa.LW:
			f["control-action"] = "Ler memória + gravar rd"
		case i.Operacao == isa.SW:
			f["control-action"] = "Escrever memória"
		default:
			f["control-action"] = "Operar + gravar rd"
		}
	}

	if r.EhDesvio() {
		if arrivals.chegou(Execute, "regs_cmp_a") {
			f["cmp-op"] = string(i.Operacao)
			f["cmp-a"] = FormatarHexadecimal(r.OperandoA())
		}
		if arrivals.chegou(Execute, "regs_cmp_b") {
			f["cmp-b"] = FormatarHexadecimal(r.OperandoB())
			f["cmp-r"] = "NÃO · sequencial"
			if r.Result.DesvioTomado {
				f["cmp-r"] = "SIM · tomado"
			}
		}
		if arrivals.chegou(Execute, "cmp_next") {
			f["branch-choice"] = "Desvio não tomado"
			if r.Result.DesvioTomado {
				f["branch-choice"] = "Desvio tomado"
			}
			f["next"] = FormatarHexadecimal(r.Result.PCSemInterrupcao)
		}
	} else {
		if arrivals.chegou(Execute, "regs_alu") {
			f["alu-a"] = FormatarHexadecimal(r.OperandoA())
			f["alu-op"] = string(i.Operacao)
			if r.AcessaMemoria() {
				f["alu-op"] = "ADD · endereço"
			}
		}
		if arrivals.chegou(Execute, "regs_b_alu") || arrivals.chegou(Execute, "imm_alu") {
			f["alu-b"] = FormatarHexadecimal(r.OperandoBUla())
			f["alu-r"] = FormatarHexadecimal(r.Result.Valor)
			if r.AcessaMemoria() {
				f["alu-r"] = FormatarHexadecimal(r.Result.EnderecoEfetivo)
			}
		}
	}
	writeReady := arrivals.chegou(Execute, "alu_wb")
	if i.Operacao == isa.LW {
		writeReady = arrivals.chegou(Memory, "data_wb")
	}
	if r.TemResultado() && writeReady {
		f["write-reg"] = fmt.Sprintf("x%d", i.Destino)
		if i.Destino == 0 {
			f["write-reg"] = "x0 · escrita descartada"
		}
		f["write-value"] = FormatarHexadecimal(r.Result.Valor)
	}

	if arrivals.chegou(Writeback, "pc_next") {
		f["pc-plus"] = FormatarHexadecimal(r.Result.PC + 4)
		if !r.EhDesvio() {
			f["branch-choice"] = "Sequencial · PC + 4"
		}
		if !e.Concluido() {
			f["next"] = FormatarHexadecimal(r.Result.PCSemInterrupcao)
		}
	}
	if r.IRQEvent != "" && arrivals.chegou(Interrupt, "irq_control") && !e.Concluido() {
		f["next"] = FormatarHexadecimal(r.Result.ProximoPC)
	}
}
