package cli

import (
	"io"
	"strings"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/curadoria"
)

func cmdDesfazer(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	var (
		id     string
		forcar bool
	)
	for _, a := range args {
		switch {
		case a == "--forcar":
			forcar = true
		case strings.HasPrefix(a, "--") || id != "":
			return escreverErro(stdout, "uso: curador desfazer ID [--forcar]", contrato.SaidaInvalida)
		default:
			id = a
		}
	}
	if id == "" {
		return escreverErro(stdout, "uso: curador desfazer ID [--forcar]", contrato.SaidaInvalida)
	}
	res, err := curadoria.Desfazer(amb, id, forcar)
	if err != nil {
		return falhaCuradoria(stdout, err)
	}
	return imprimir(stdout, res)
}
