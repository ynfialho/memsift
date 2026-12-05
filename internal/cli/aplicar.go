package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdAplicar implementa `curador aplicar [--plano ARQUIVO|-]` (CONTRATOS §6). Stub do T00.
func cmdAplicar(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
