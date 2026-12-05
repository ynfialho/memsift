package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdPendentes implementa `curador pendentes` (CONTRATOS §6). Stub do T00.
func cmdPendentes(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
