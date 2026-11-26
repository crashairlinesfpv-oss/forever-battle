package addon

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"foreverbattle/internal/update"
)

// Ensure copies the embedded addon into the Forever AddOns folder when the
// installed copy is missing or older.
func Ensure(foreverDir string, files fs.FS) error {
	dest := filepath.Join(foreverDir, "Interface", "AddOns", "ForeverBattle")
	installed := readVersion(filepath.Join(dest, "ForeverBattle.toc"))
	shipped, err := fs.ReadFile(files, "ForeverBattle.toc")
	if err != nil {
		return err
	}
	if installed != "" && !update.Newer(versionOf(shipped), installed) {
		return nil
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	for _, name := range []string{"ForeverBattle.toc", "ForeverBattle.lua", "notice.lua"} {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			if name == "notice.lua" && errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return err
		}
		if err := os.WriteFile(filepath.Join(dest, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func Version(foreverDir string) string {
	return readVersion(filepath.Join(foreverDir, "Interface", "AddOns", "ForeverBattle", "ForeverBattle.toc"))
}

func readVersion(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return versionOf(data)
}

func versionOf(toc []byte) string {
	for _, line := range strings.Split(string(toc), "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if strings.HasPrefix(line, "## Version:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "## Version:"))
		}
	}
	return ""
}
