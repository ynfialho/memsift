//go:build windows

package estado

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

const (
	lockfileFailImmediately = 0x1
	lockfileExclusiveLock   = 0x2
	erroLockViolation       = syscall.Errno(33)
	erroIOPending           = syscall.Errno(997)
	deslocamentoTrava       = 0x7fffffff
)

var (
	kernel32         = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = kernel32.NewProc("LockFileEx")
	procUnlockFileEx = kernel32.NewProc("UnlockFileEx")
)

func travarArquivo(f *os.File) (bool, error) {
	ol := syscall.Overlapped{OffsetHigh: deslocamentoTrava}
	r, _, err := procLockFileEx.Call(f.Fd(), lockfileExclusiveLock|lockfileFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
	if r != 0 {
		return true, nil
	}
	if errors.Is(err, erroLockViolation) || errors.Is(err, erroIOPending) {
		return false, nil
	}
	return false, err
}

func soltarArquivo(f *os.File) error {
	ol := syscall.Overlapped{OffsetHigh: deslocamentoTrava}
	r, _, err := procUnlockFileEx.Call(f.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&ol)))
	if r == 0 {
		return err
	}
	return nil
}
