// Comando curador: executável do plugin memsift. Só monta o Ambiente a partir
// do processo e entrega o trabalho para internal/cli.
package main

import (
	"os"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/cli"
)

func main() {
	os.Exit(cli.Rodar(os.Args[1:], os.Stdin, os.Stdout, ambiente.DoProcesso))
}
