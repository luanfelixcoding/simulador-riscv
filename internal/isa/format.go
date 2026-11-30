package isa

import "fmt"

// Formata apenas instruções já aceitas pelo decodificador
func (i Instrucao) FormatarInstrucao() string {
	switch i.CodigoOperacao {
	case 0x13:
		imm := i.ImediatoI
		if i.Operacao == SLLI || i.Operacao == SRLI || i.Operacao == SRAI {
			imm = int32(i.Fonte2)
		}
		return fmt.Sprintf("%s x%d, x%d, %d", i.Operacao, i.Destino, i.Fonte1, imm)
	case 0x03:
		return fmt.Sprintf("LW x%d, %d(x%d)", i.Destino, i.ImediatoI, i.Fonte1)
	case 0x23:
		return fmt.Sprintf("SW x%d, %d(x%d)", i.Fonte2, i.ImediatoS, i.Fonte1)
	case 0x63:
		return fmt.Sprintf("%s x%d, x%d, %+d", i.Operacao, i.Fonte1, i.Fonte2, i.ImediatoB)
	default:
		return fmt.Sprintf("%s x%d, x%d, x%d", i.Operacao, i.Destino, i.Fonte1, i.Fonte2)
	}
}
