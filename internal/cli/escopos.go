package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/curadoria"
)

func cmdEscopos(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	todos, ok := apenasTodos(args)
	if !ok {
		return escreverErro(stdout, "uso: curador escopos [--todos]", contrato.SaidaInvalida)
	}
	res, err := curadoria.Escopos(amb, todos)
	if err != nil {
		return falhaCuradoria(stdout, err)
	}
	return imprimir(stdout, res)
}
