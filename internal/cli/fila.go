package cli

import (
	"io"
	"strings"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
)

func cmdFila(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) > 0 {
		return escreverErro(stdout, "fila não aceita argumentos: "+strings.Join(args, " "), contrato.SaidaInvalida)
	}
	fila, err := estado.LerFila(amb)
	if err != nil {
		return escreverErro(stdout, err.Error(), contrato.SaidaErroEstado)
	}
	if err := escreverJSON(stdout, fila); err != nil {
		return contrato.SaidaErroEstado
	}
	return contrato.SaidaOK
}
