package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/hooks"
)

func cmdHook(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	hooks.Rodar(amb, args, stdin, stdout)
	return contrato.SaidaOK
}
