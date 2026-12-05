package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/curadoria"
)

func cmdMarcarCurado(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) > 0 {
		return escreverErro(stdout, "uso: curador marcar-curado", contrato.SaidaInvalida)
	}
	res, err := curadoria.MarcarCurado(amb)
	if err != nil {
		return falhaCuradoria(stdout, err)
	}
	return imprimir(stdout, res)
}
