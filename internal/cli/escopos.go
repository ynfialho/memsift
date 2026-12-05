package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdEscopos implementa `curador escopos [--todos]` (CONTRATOS §6). Stub do T00.
func cmdEscopos(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
