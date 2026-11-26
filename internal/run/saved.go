package run

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

func changedSavedLines(forever string, seen map[string]time.Time) []string {
	matches, err := filepath.Glob(filepath.Join(forever, "WTF", "Account", "*", "SavedVariables", "ForeverBattle.lua"))
	if err != nil {
		return nil
	}
	var out []string
	for _, match := range matches {
		info, err := os.Stat(match)
		if err != nil {
			continue
		}
		if prev, ok := seen[match]; ok && !info.ModTime().After(prev) {
			continue
		}
		seen[match] = info.ModTime()
		data, err := os.ReadFile(match)
		if err != nil {
			continue
		}
		out = append(out, findLines(string(data))...)
	}
	return out
}

func findLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		i := strings.Index(line, "FB1|")
		if i < 0 {
			continue
		}
		out = append(out, luaString(line[i:]))
	}
	return out
}

// luaString reads an FB1 payload out of a SavedVariables quote, stopping at the
// closing quote and turning \" and \\ back into the characters the addon sent.
func luaString(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\\' && i+1 < len(s) {
			b.WriteByte(s[i+1])
			i++
			continue
		}
		if c == '"' {
			break
		}
		b.WriteByte(c)
	}
	return b.String()
}
