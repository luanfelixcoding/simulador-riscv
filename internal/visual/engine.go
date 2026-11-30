// Package visual transforma a execução real em etapas de apresentação.
// Não implementa a ISA: cada instrução é executada uma única vez por Maquina.Passo.
package visual

import (
	"fmt"
	"math"
	"time"

	isa "simriscv/internal/isa"
	maquina "simriscv/internal/machine"
)

type Stage int

const Idle Stage = -1

const (
	Fetch Stage = iota
	Decode
	Execute
	Memory
	Writeback
	Interrupt
)

func (s Stage) String() string {
	if s < 0 || s > Interrupt {
		return "Pronto"
	}
	return []string{"Busca", "Decodificação", "Execução", "Memória / E/S", "Gravação e PC", "Interrupção"}[s]
}

type Config struct {
	Name           string
	Words, Handler []uint32
	Input          string
	Period         uint32
	Limit          int
}

type Record struct {
	Before, After maquina.Estado
	Result        maquina.ResultadoPasso
	Changed       [32]bool
	IRQEvent      string
}

func (r *Record) AcessaMemoria() bool {
	return r.Result.Operacao == isa.LW || r.Result.Operacao == isa.SW
}
func (r *Record) EhDesvio() bool     { return r.Result.Instrucao.CodigoOperacao == 0x63 }
func (r *Record) TemResultado() bool { return !r.EhDesvio() && r.Result.Operacao != isa.SW }
func (r *Record) OperandoA() uint32  { return r.Before.Registradores[r.Result.Instrucao.Fonte1] }
func (r *Record) OperandoB() uint32  { return r.Before.Registradores[r.Result.Instrucao.Fonte2] }
func (r *Record) Imediato() int32 {
	i := r.Result.Instrucao
	switch i.CodigoOperacao {
	case 0x23:
		return i.ImediatoS
	case 0x63:
		return i.ImediatoB
	case 0x13:
		if i.Operacao == isa.SLLI || i.Operacao == isa.SRLI || i.Operacao == isa.SRAI {
			return int32(i.Fonte2)
		}
	}
	return i.ImediatoI
}
func (r *Record) OperandoBUla() uint32 {
	i := r.Result.Instrucao
	if i.CodigoOperacao == 0x33 || i.CodigoOperacao == 0x0b {
		return r.OperandoB()
	}
	return uint32(r.Imediato())
}

type Engine struct {
	Config                    Config
	Machine                   *maquina.Maquina
	State                     maquina.Estado
	Current, Last             *Record
	Stage                     Stage
	Progress, Speed           float64
	Playing, Single, Animated bool
	Steps                     int
	Fault                     error
	LimitReached              bool
	Revision                  uint64
	History                   []string
	output                    string
	visualSpeed               float64
	pausarAoFimDaEtapa        bool
}

func NovoMotor(cfg Config) (*Engine, error) {
	if cfg.Limit == 0 {
		cfg.Limit = 100
	}
	e := &Engine{Animated: true, Speed: 1, visualSpeed: 1, Stage: Idle}
	if err := e.Carregar(cfg); err != nil {
		return nil, err
	}
	return e, nil
}

// Load valida uma máquina candidata antes de substituir a sessão atual.
func (e *Engine) Carregar(cfg Config) error {
	if len(cfg.Words) == 0 {
		return fmt.Errorf("arquivo .hex vazio: nenhuma instrução carregada")
	}
	if cfg.Limit < 1 || cfg.Limit > 1000000 {
		return fmt.Errorf("o limite deve estar entre 1 e 1000000 passos")
	}
	if (cfg.Period == 0) != (len(cfg.Handler) == 0) {
		return fmt.Errorf("informe período positivo e arquivo do tratador juntos")
	}
	m, err := maquina.Nova(cfg.Words)
	if err != nil {
		return err
	}
	if cfg.Period > 0 {
		if err = m.ConfigurarTemporizador(cfg.Period, cfg.Handler); err != nil {
			return err
		}
	}
	if err = m.FornecerEntrada(cfg.Input); err != nil {
		return err
	}
	cfg.Words = append([]uint32(nil), cfg.Words...)
	cfg.Handler = append([]uint32(nil), cfg.Handler...)
	e.Config = cfg
	e.Machine = m
	e.State = m.CapturarEstado()
	e.Current = nil
	e.Last = nil
	e.Stage = Idle
	e.Progress = 0
	e.Playing = false
	e.Single = false
	e.pausarAoFimDaEtapa = false
	e.Steps = 0
	e.Fault = nil
	e.LimitReached = false
	e.History = nil
	e.output = ""
	e.Revision++
	return nil
}
func (e *Engine) Reiniciar() error { return e.Carregar(e.Config) }
func (e *Engine) Concluido() bool  { return e.Current == nil && e.State.Concluida }
func (e *Engine) DefinirLimite(n int) error {
	if n < 1 || n > 1000000 {
		return fmt.Errorf("limite: use de 1 a 1000000 passos")
	}
	e.Config.Limit = n
	e.LimitReached = e.Current == nil && e.Steps >= n && !e.Concluido()
	e.Revision++
	return nil
}
func (e *Engine) Iniciar(single bool) {
	if e.Fault != nil || e.Concluido() {
		return
	}
	e.Single = single
	e.pausarAoFimDaEtapa = false
	e.Playing = true
	e.visualSpeed = e.Speed
	if e.Current == nil {
		e.iniciarInstrucao()
	}
	e.Revision++
}
func (e *Engine) Pausar() { e.Playing = false; e.Revision++ }
func (e *Engine) DefinirAnimacao(v bool) {
	e.Animated = v
	if !v && e.Current != nil {
		if e.pausarAoFimDaEtapa {
			e.Progress = 1
			e.Playing = false
			e.pausarAoFimDaEtapa = false
		} else {
			e.concluirInstrucao()
		}
	}
	e.Revision++
}

func (e *Engine) iniciarInstrucao() bool {
	if e.State.Concluida {
		e.Playing = false
		return false
	}
	if e.Steps >= e.Config.Limit {
		e.Playing = false
		e.LimitReached = true
		e.Revision++
		return false
	}
	before := e.Machine.CapturarEstado()
	before.Saida = e.output
	result, err := e.Machine.Passo()
	if err != nil {
		e.Fault = err
		e.Playing = false
		e.State = e.Machine.CapturarEstado()
		e.State.Saida = e.output
		e.Revision++
		return false
	}
	e.output += e.Machine.ConsumirSaida()
	after := e.Machine.CapturarEstado()
	after.Saida = e.output
	r := &Record{Before: before, After: after, Result: result}
	for i := range r.Changed {
		r.Changed[i] = before.Registradores[i] != after.Registradores[i]
	}
	if !before.Interrupcao.Ativo && after.Interrupcao.Ativo {
		r.IRQEvent = "enter"
	}
	if before.Interrupcao.Ativo && !after.Interrupcao.Ativo {
		r.IRQEvent = "return"
	}
	e.Current = r
	e.Stage = Fetch
	e.Progress = 0
	e.Steps++
	e.Revision++
	return true
}
func (e *Engine) concluirInstrucao() {
	if e.Current == nil {
		return
	}
	r := e.Current
	e.State = r.After
	e.Last = r
	e.Current = nil
	e.Stage = Idle
	e.Progress = 0
	line := fmt.Sprintf("%04d  PC %08x → %08x  %s", e.Steps, r.Result.PC, r.Result.ProximoPC, r.Result.Instrucao.FormatarInstrucao())
	if r.IRQEvent == "enter" {
		line += " · entrada no tratador"
	}
	if r.IRQEvent == "return" {
		line += " · retorno"
	}
	e.History = append(e.History, line)
	if len(e.History) > 500 {
		copy(e.History, e.History[len(e.History)-500:])
		e.History = e.History[:500]
	}
	if e.Single || e.State.Concluida {
		e.Playing = false
	}
	e.Revision++
}
func (e *Engine) etapas() []Stage {
	p := []Stage{Fetch, Decode, Execute}
	if e.Current != nil && e.Current.AcessaMemoria() {
		p = append(p, Memory)
	}
	p = append(p, Writeback)
	if e.Current != nil && e.Current.IRQEvent != "" {
		p = append(p, Interrupt)
	}
	return p
}
func (e *Engine) avancar() {
	if e.Current == nil {
		e.iniciarInstrucao()
		return
	}
	p := e.etapas()
	for i, s := range p {
		if e.Stage == s {
			if i+1 < len(p) {
				e.Stage = p[i+1]
				e.Progress = 0
				e.Revision++
				return
			}
			break
		}
	}
	e.concluirInstrucao()
	if e.Playing {
		e.iniciarInstrucao()
	}
}
func (e *Engine) AvancarEtapa() {
	e.Playing = false
	if e.Fault != nil || e.Concluido() || e.LimitReached {
		return
	}
	if e.Current != nil && e.Progress >= 1 {
		e.avancar()
	}
	if e.Current == nil && !e.iniciarInstrucao() {
		return
	}
	e.Single = false
	e.pausarAoFimDaEtapa = e.Animated
	e.Playing = e.Animated
	e.visualSpeed = e.Speed
	if !e.Animated {
		e.Progress = 1
	}
	e.Revision++
}
func (e *Engine) AtualizarTempo(elapsed time.Duration) {
	if !e.Playing {
		return
	}
	if e.Current == nil && !e.iniciarInstrucao() {
		return
	}
	if !e.Animated {
		e.concluirInstrucao()
		return
	}
	dt := math.Min(.048, math.Max(0, elapsed.Seconds()))
	target := math.Max(.25, math.Min(4, e.Speed))
	e.visualSpeed += (target - e.visualSpeed) * (1 - math.Exp(-dt/.16))
	duration := math.Max(1, float64(len(e.Rotas()))) * 1.45 / e.visualSpeed
	e.Progress += dt / duration
	if e.Progress >= 1 {
		if e.pausarAoFimDaEtapa {
			e.Progress = 1
			e.Playing = false
			e.pausarAoFimDaEtapa = false
			e.Revision++
			return
		}
		remainder := (e.Progress - 1) * duration
		e.avancar()
		if e.Current != nil && e.Playing {
			e.Progress = remainder / (math.Max(1, float64(len(e.Rotas()))) * 1.45 / e.visualSpeed)
		}
	}
}

// EstadoVisivel exposes each change when its signal reaches the corresponding block.
func (e *Engine) EstadoVisivel() maquina.Estado {
	return e.montarEstadoVisivel(e.calcularChegadas())
}

func (e *Engine) montarEstadoVisivel(arrivals signalArrivals) maquina.Estado {
	r := e.Current
	if r == nil {
		return e.State
	}
	s := r.Before
	if arrivals.chegou(Fetch, "pc_ram") {
		s.Barramento = maquina.Transferencia{Endereco: r.Result.PC, Controle: maquina.Leitura}
	}
	if arrivals.chegou(Fetch, "ram_ir") {
		s.Barramento.Dados = r.Result.Palavra
	}

	if r.AcessaMemoria() {
		if arrivals.chegou(Memory, "addr_"+r.regiaoMemoria()) {
			s.Barramento = maquina.Transferencia{Endereco: r.Result.EnderecoEfetivo, Controle: r.After.Barramento.Controle}
		}
		if arrivals.chegou(Memory, r.rotaDadosMemoria()) {
			s.Barramento = r.After.Barramento
			s.RAM, s.VRAM, s.TextoVRAM = r.After.RAM, r.After.VRAM, r.After.TextoVRAM
			s.Entrada, s.Saida = r.After.Entrada, r.After.Saida
		}
	}

	if arrivals.chegou(Writeback, "wb_regs") && r.IRQEvent != "return" {
		s.Registradores = r.After.Registradores
	}
	if arrivals.chegou(Writeback, "next_pc") && r.IRQEvent != "return" {
		s.PC = r.Result.PCSemInterrupcao
		if r.IRQEvent == "" {
			s.Concluida = r.After.Concluida
			s.Interrupcao = r.After.Interrupcao
		}
	}
	switch r.IRQEvent {
	case "enter":
		if arrivals.chegou(Interrupt, "save_context") {
			s.PC = r.After.PC
			s.Interrupcao = r.After.Interrupcao
		}
	case "return":
		if arrivals.chegou(Interrupt, "restore_context") {
			s.Registradores = r.After.Registradores
			s.Interrupcao = r.After.Interrupcao
		}
		if arrivals.chegou(Interrupt, "next_pc") {
			s.PC = r.After.PC
		}
	}
	return s
}

func (e *Engine) PassosVisiveis() int {
	if e.Current != nil && !e.calcularChegadas().chegou(Writeback, "next_pc") {
		return e.Steps - 1
	}
	return e.Steps
}

func (e *Engine) RegistroAtual() *Record {
	if e.Current != nil {
		return e.Current
	}
	return e.Last
}
func (e *Engine) Situacao() string {
	if e.Fault != nil {
		return "Erro: " + e.Fault.Error()
	}
	if e.Concluido() {
		return "Concluído"
	}
	if e.LimitReached {
		return "Limite atingido: aumente o limite para continuar"
	}
	if e.Playing {
		return "Executando"
	}
	if e.Current != nil {
		return "Pausado"
	}
	return "Pronto"
}
func (e *Engine) Rotas() []string {
	r := e.Current
	if r == nil {
		return nil
	}
	i := r.Result.Instrucao
	switch e.Stage {
	case Fetch:
		return []string{"pc_ram", "ram_ir"}
	case Decode:
		return []string{"ir_regs"}
	case Execute:
		if r.EhDesvio() {
			return []string{"regs_cmp_a", "regs_cmp_b", "cmp_next"}
		}
		operand := "imm_alu"
		if i.CodigoOperacao == 0x33 || i.CodigoOperacao == 0x0b {
			operand = "regs_b_alu"
		}
		out := "alu_wb"
		if r.AcessaMemoria() {
			out = "alu_addr"
		}
		return []string{"regs_alu", operand, out}
	case Memory:
		region := r.regiaoMemoria()
		p := []string{"alu_addr", "addr_" + region}
		if i.Operacao == isa.SW {
			return append(p, "cpu_data", r.rotaDadosMemoria(), "ctrl_"+region)
		}
		return append(p, r.rotaDadosMemoria(), "data_wb", "ctrl_"+region)
	case Writeback:
		p := []string{}
		if r.Result.EscreveRegistrador {
			source := "alu_wb"
			if r.Result.Operacao == isa.LW {
				source = "data_wb"
			}
			p = append(p, source, "wb_regs")
		}
		return append(p, "pc_next", "next_pc")
	case Interrupt:
		if r.IRQEvent == "enter" {
			return []string{"timer_irq", "irq_control", "save_context"}
		}
		return []string{"restore_context", "irq_control", "next_pc"}
	}
	return nil
}

func (r *Record) regiaoMemoria() string {
	switch a := r.Result.EnderecoEfetivo; {
	case a >= maquina.InicioVRAM+maquina.TamanhoVRAM:
		return "io"
	case a >= maquina.InicioVRAM:
		return "vram"
	default:
		return "ram"
	}
}

func (r *Record) rotaDadosMemoria() string {
	region := r.regiaoMemoria()
	if r.Result.Operacao == isa.SW {
		return "data_" + region
	}
	return region + "_data"
}
