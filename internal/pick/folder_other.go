//go:build !windows

package pick

import (
	"log"
	"os/exec"
	"runtime"
	"strings"
)

// Folder opens a directory chooser. suggested is highlighted when it exists.
// The bool is false when the user cancels or no chooser is available.
func Folder(suggested, instructions string) (string, bool) {
	if runtime.GOOS == "darwin" {
		return chooseApple(suggested, instructions)
	}
	return chooseLinux(suggested, instructions)
}

func chooseLinux(suggested, instructions string) (string, bool) {
	if path, err := exec.LookPath("zenity"); err == nil {
		args := []string{"--file-selection", "--directory", "--title", instructions}
		if suggested != "" {
			args = append(args, "--filename", suggested+"/")
		}
		return command(path, args...)
	}
	if path, err := exec.LookPath("kdialog"); err == nil {
		args := []string{"--getexistingdirectory", suggested, "--title", instructions}
		if suggested == "" {
			args = []string{"--getexistingdirectory", ".", "--title", instructions}
		}
		return command(path, args...)
	}
	log.Print("could not open a folder chooser")
	return "", false
}

func chooseApple(suggested, instructions string) (string, bool) {
	script := `POSIX path of (choose folder with prompt "` + escapeApple(instructions) + `")`
	if suggested != "" {
		script = `POSIX path of (choose folder with prompt "` + escapeApple(instructions) + `" default location POSIX file "` + escapeApple(suggested) + `")`
	}
	return command("osascript", "-e", script)
}

func escapeApple(text string) string {
	return strings.ReplaceAll(text, `"`, `'`)
}

func command(name string, args ...string) (string, bool) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", false
	}
	path := strings.TrimSpace(string(out))
	if path == "" {
		return "", false
	}
	return path, true
}
