package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// cmdInventario implementa `curador inventario` (CONTRATOS §6). Stub do T00.
func cmdInventario(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	return naoImplementado(stdout)
}
