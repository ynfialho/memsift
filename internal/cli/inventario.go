package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/gitutil"
	"github.com/ynfialho/memsift/internal/inventario"
)

func cmdInventario(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) > 0 {
		return escreverErro(stdout, "uso: curador inventario", contrato.SaidaInvalida)
	}
	raiz, _ := gitutil.Raiz(amb.Cwd)
	inv, err := inventario.Montar(amb, raiz)
	if err != nil {
		return escreverErro(stdout, err.Error(), contrato.SaidaErroEstado)
	}
	if err := escreverJSON(stdout, inv); err != nil {
		return contrato.SaidaErroEstado
	}
	return contrato.SaidaOK
}
