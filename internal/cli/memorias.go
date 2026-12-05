package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdMemorias implementa `curador memorias [--todos]` (CONTRATOS §6). Stub do T00.
func cmdMemorias(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
