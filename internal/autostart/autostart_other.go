//go:build !linux && !darwin && !windows

package autostart

func Install(exe string) error { return nil }
