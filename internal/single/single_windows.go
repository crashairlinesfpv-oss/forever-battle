//go:build windows

package single

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows"
)

type Lock struct {
	handle windows.Handle
}

func Acquire(path string) (*Lock, error) {
	_ = path
	name, err := windows.UTF16PtrFromString(`Local\ForeverBattle`)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateMutex(nil, false, name)
	if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		if handle != 0 {
			windows.CloseHandle(handle)
		}
		return nil, fmt.Errorf("forever battle is already running")
	}
	if err != nil {
		return nil, err
	}
	return &Lock{handle: handle}, nil
}

func (l *Lock) Release() {
	if l != nil && l.handle != 0 {
		windows.CloseHandle(l.handle)
	}
}
