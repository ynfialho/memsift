package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdMarcarCurado implementa `curador marcar-curado` (CONTRATOS §6). Stub do T00.
func cmdMarcarCurado(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
