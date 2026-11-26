//go:build !windows

package single

import (
	"fmt"
	"os"
	"syscall"
)

type Lock struct {
	file *os.File
}

func Acquire(path string) (*Lock, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		file.Close()
		return nil, fmt.Errorf("forever battle is already running")
	}
	return &Lock{file: file}, nil
}

func (l *Lock) Release() {
	if l != nil && l.file != nil {
		l.file.Close()
	}
}
