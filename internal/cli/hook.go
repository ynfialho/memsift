package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdHook implementa `curador hook session-end|session-start|pre-compact` (CONTRATOS §6). Stub do T00.
func cmdHook(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
