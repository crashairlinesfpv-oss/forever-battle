//go:build !windows

package notify

import (
	"fmt"
	"os/exec"
	"runtime"
)

func Notify(title, text string) {
	switch runtime.GOOS {
	case "darwin":
		_ = exec.Command("osascript", "-e", fmt.Sprintf("display notification %q with title %q", text, title)).Start()
	default:
		if _, err := exec.LookPath("notify-send"); err == nil {
			_ = exec.Command("notify-send", title, text).Start()
			return
		}
		fmt.Printf("%s: %s\n", title, text)
	}
}
