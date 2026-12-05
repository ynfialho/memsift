package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdDesfazer implementa `curador desfazer ID [--forcar]` (CONTRATOS §6). Stub do T00.
func cmdDesfazer(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
