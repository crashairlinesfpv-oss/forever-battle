//go:build !windows

package wowfind

import (
	"os/exec"
	"strings"
)

// GameOpen reports whether the World of Warcraft client is running.
func GameOpen() bool {
	out, err := exec.Command("ps", "-A", "-o", "command=").Output()
	if err != nil {
		return false
	}
	text := strings.ToLower(string(out))
	return strings.Contains(text, "wow.exe") || strings.Contains(text, "world of warcraft")
}
