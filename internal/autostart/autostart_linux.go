//go:build linux

package autostart

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Install(exe string) error {
	if os.Getenv("XDG_RUNTIME_DIR") != "" {
		if err := installSystemd(exe); err == nil {
			return nil
		}
	}
	return installDesktop(exe)
}

func installSystemd(exe string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".config", "systemd", "user")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	unit := fmt.Sprintf(`[Unit]
Description=Forever Battle launcher

[Service]
ExecStart=%s
Restart=on-failure
RestartSec=15

[Install]
WantedBy=default.target
`, exe)
	if err := os.WriteFile(filepath.Join(dir, "forever-battle.service"), []byte(unit), 0o644); err != nil {
		return err
	}
	if err := exec.Command("systemctl", "--user", "daemon-reload").Run(); err != nil {
		return err
	}
	return exec.Command("systemctl", "--user", "enable", "forever-battle.service").Run()
}

func installDesktop(exe string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	dir := filepath.Join(home, ".config", "autostart")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	entry := fmt.Sprintf(`[Desktop Entry]
Type=Application
Version=1.0
Name=Forever Battle
Comment=WoW level-ups for Telegram
Exec=%s
Terminal=false
X-GNOME-Autostart-enabled=true
`, exe)
	return os.WriteFile(filepath.Join(dir, "forever-battle.desktop"), []byte(entry), 0o644)
}
