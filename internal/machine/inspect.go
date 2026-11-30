package maquina

import (
	"encoding/binary"
	"fmt"
)

// Uma cópia da última transferência concluída no barramento
type Transferencia struct {
	Endereco uint32
	Dados    uint32
	Controle Controle
}

// Descreve a convenção local de temporizador
type EstadoInterrupcao struct {
	Periodo, Contagem   uint32
	Ativo               bool
	Atendidas           uint64
	PCSalvo             uint32
	RegistradoresSalvos [32]uint32
}

type Estado struct {
	PC                        uint32
	Registradores             [32]uint32
	RAM, VRAM                 []byte
	TextoVRAM, Entrada, Saida string
	Barramento                Transferencia
	Interrupcao               EstadoInterrupcao
	BytesPrograma             uint32
	Concluida                 bool
}

func (m *Maquina) CapturarEstado() Estado {
	b := m.barramento
	i := b.interrupcao
	return Estado{
		PC: m.pc, Registradores: m.registradores,
		RAM: append([]byte(nil), b.ram.dados...), VRAM: append([]byte(nil), b.vram.dados[:]...),
		TextoVRAM: m.TextoVRAM(), Entrada: string(b.perifericos.entrada), Saida: textoASCII(b.perifericos.saida),
		Barramento:    Transferencia{b.Endereco, b.Dados, b.Controle},
		Interrupcao:   EstadoInterrupcao{i.periodo, i.contagem, i.ativo, i.atendidas, i.pcSalvo, i.registradoresSalvos},
		BytesPrograma: m.bytesPrograma, Concluida: m.Concluida(),
	}
}

// Inspeciona RAM, VRAM e as duas portas de leitura
func (e Estado) LerPalavra(endereco uint32) (uint32, error) {
	if endereco%4 != 0 {
		return 0, fmt.Errorf("endereço desalinhado: 0x%08x; use múltiplos de 4", endereco)
	}
	switch {
	case endereco < TamanhoRAM:
		if int(endereco)+4 > len(e.RAM) {
			return 0, fmt.Errorf("fora da RAM")
		}
		return binary.LittleEndian.Uint32(e.RAM[endereco : endereco+4]), nil
	case endereco >= InicioVRAM && endereco < InicioVRAM+TamanhoVRAM:
		offset := endereco - InicioVRAM
		if int(offset)+4 > len(e.VRAM) {
			return 0, fmt.Errorf("fora da VRAM")
		}
		return binary.LittleEndian.Uint32(e.VRAM[offset : offset+4]), nil
	case endereco == PortaEntrada:
		if e.Entrada == "" {
			return 0, nil
		}
		return uint32(e.Entrada[0]), nil
	case endereco == PortaEstado:
		if e.Entrada != "" {
			return 3, nil
		}
		return 2, nil
	case endereco == PortaSaida || endereco == PortaRetorno:
		return 0, fmt.Errorf("porta de escrita: 0x%08x", endereco)
	default:
		return 0, fmt.Errorf("endereço reservado ou porta não implementada: 0x%08x", endereco)
	}
}
