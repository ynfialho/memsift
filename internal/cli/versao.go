package cli

import (
	"io"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

// Versao é preenchida no build com
// -ldflags "-X github.com/ynfialho/memsift/internal/cli.Versao=<versão>".
var Versao = "dev"

func cmdVersao(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	if err := escreverJSON(stdout, contrato.SaidaVersao{Versao: Versao}); err != nil {
		return contrato.SaidaErroEstado
	}
	return contrato.SaidaOK
}
