package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdAvistamentos implementa `curador avistamentos listar|registrar|recusar` (CONTRATOS §6). Stub do T00.
func cmdAvistamentos(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
