package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/curadoria"
)

func cmdMemorias(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	todos, ok := apenasTodos(args)
	if !ok {
		return escreverErro(stdout, "uso: curador memorias [--todos]", contrato.SaidaInvalida)
	}
	res, err := curadoria.Memorias(amb, todos)
	if err != nil {
		return falhaCuradoria(stdout, err)
	}
	return imprimir(stdout, res)
}

func apenasTodos(args []string) (todos, ok bool) {
	for _, a := range args {
		if a != "--todos" {
			return false, false
		}
		todos = true
	}
	return todos, true
}
