// Package programs disponibiliza os exemplos dentro do executável, sem depender do diretório de trabalho do usuário.
package programs

import "embed"

//go:embed *.hex
var Files embed.FS
