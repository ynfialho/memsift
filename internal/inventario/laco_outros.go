//go:build !windows

package inventario

import (
	"errors"
	"syscall"
)

func lacoDeLink(err error) bool {
	return errors.Is(err, syscall.ELOOP)
}
