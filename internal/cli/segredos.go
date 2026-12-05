package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdSegredos implementa `curador segredos [ARQUIVO|-]` (CONTRATOS §6). Stub do T00.
func cmdSegredos(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
