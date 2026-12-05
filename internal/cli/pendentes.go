package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/curadoria"
)

func cmdPendentes(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) > 0 {
		return escreverErro(stdout, "uso: curador pendentes", contrato.SaidaInvalida)
	}
	res, err := curadoria.Pendentes(amb)
	if err != nil {
		return falhaCuradoria(stdout, err)
	}
	return imprimir(stdout, res)
}

func imprimir(stdout io.Writer, v any) int {
	if err := escreverJSON(stdout, v); err != nil {
		return contrato.SaidaErroEstado
	}
	return contrato.SaidaOK
}

func falhaCuradoria(stdout io.Writer, err error) int {
	if curadoria.EhEntrada(err) {
		return escreverErro(stdout, err.Error(), contrato.SaidaInvalida)
	}
	return escreverErro(stdout, err.Error(), contrato.SaidaErroEstado)
}
