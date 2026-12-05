package inventario

import (
	"errors"
	"syscall"
)

const erroNaoResolve syscall.Errno = 1921

func lacoDeLink(err error) bool {
	return errors.Is(err, syscall.ELOOP) || errors.Is(err, erroNaoResolve)
}
