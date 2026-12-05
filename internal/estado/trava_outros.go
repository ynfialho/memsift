//go:build !(darwin || linux || freebsd || openbsd || netbsd || dragonfly || windows)

package estado

import (
	"errors"
	"os"
)

var errTravaSemSuporte = errors.New("trava de arquivo não suportada neste sistema")

func travarArquivo(f *os.File) (bool, error) {
	return false, errTravaSemSuporte
}

func soltarArquivo(f *os.File) error {
	return errTravaSemSuporte
}
