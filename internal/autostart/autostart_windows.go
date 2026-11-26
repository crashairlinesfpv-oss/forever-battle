//go:build windows

package autostart

import (
	"golang.org/x/sys/windows/registry"
)

func Install(exe string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue("ForeverBattle", exe)
}
