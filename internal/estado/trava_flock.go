//go:build darwin || linux || freebsd || openbsd || netbsd || dragonfly

package estado

import (
	"errors"
	"os"
	"syscall"
)

func travarArquivo(f *os.File) (bool, error) {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		switch {
		case err == nil:
			return true, nil
		case errors.Is(err, syscall.EINTR):
			continue
		case errors.Is(err, syscall.EWOULDBLOCK), errors.Is(err, syscall.EAGAIN):
			return false, nil
		default:
			return false, err
		}
	}
}

func soltarArquivo(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}
