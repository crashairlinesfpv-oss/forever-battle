package wowfind

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf16"
)

// Find looks for a World of Warcraft Forever install and returns its _forever_ directory.
func Find(extra []string) string {
	var roots []string
	if dir := os.Getenv("BATTLE_WOW"); dir != "" {
		roots = append(roots, dir)
	}
	roots = append(roots, extra...)
	roots = append(roots, productDBRoots()...)
	roots = append(roots, commonRoots()...)
	for _, root := range roots {
		if dir := foreverDir(root); dir != "" {
			return dir
		}
	}
	for _, root := range searchRoots() {
		if dir := walk(root, 8, 4000); dir != "" {
			return dir
		}
	}
	return ""
}

// Resolve returns the _forever_ directory for a picked or detected folder.
// The folder itself, its parent, or the World of Warcraft folder that contains it are all accepted.
func Resolve(path string) string {
	path = strings.Trim(path, `"'`)
	current := path
	for i := 0; i < 5 && current != ""; i++ {
		if dir := foreverDir(current); dir != "" {
			return dir
		}
		next := filepath.Dir(current)
		if next == current {
			break
		}
		current = next
	}
	return ""
}

func foreverDir(path string) string {
	if path == "" {
		return ""
	}
	path = strings.Trim(path, `"'`)
	if filepath.Base(path) == "_forever_" {
		info, err := os.Stat(path)
		if err == nil && info.IsDir() {
			return path
		}
		return ""
	}
	child := filepath.Join(path, "_forever_")
	info, err := os.Stat(child)
	if err == nil && info.IsDir() {
		return child
	}
	return ""
}

func productDBRoots() []string {
	var files []string
	switch runtime.GOOS {
	case "windows":
		files = append(files, filepath.Join(os.Getenv("ProgramData"), "Battle.net", "Agent", "product.db"))
	case "darwin":
		home, _ := os.UserHomeDir()
		files = append(files, filepath.Join(home, "Library", "Application Support", "Battle.net", "Agent", "product.db"))
	default:
		home, _ := os.UserHomeDir()
		files = append(files,
			filepath.Join(home, ".wine", "drive_c", "ProgramData", "Battle.net", "Agent", "product.db"),
			filepath.Join(home, ".local", "share", "bottles", "bottles"),
		)
	}
	var roots []string
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		roots = append(roots, pathsInProductDB(data)...)
	}
	return roots
}

// pathsInProductDB pulls path-like strings out of Battle.net's product.db.
func pathsInProductDB(data []byte) []string {
	var found []string
	for _, text := range append(asciiStrings(data), utf16Strings(data)...) {
		if strings.Contains(text, "World of Warcraft") || strings.Contains(text, "_forever_") {
			found = append(found, text)
		}
	}
	return found
}

func asciiStrings(data []byte) []string {
	var out []string
	var cur []byte
	flush := func() {
		if len(cur) >= 8 {
			out = append(out, string(cur))
		}
		cur = nil
	}
	for _, b := range data {
		if b >= 32 && b < 127 {
			cur = append(cur, b)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func utf16Strings(data []byte) []string {
	var out []string
	var cur []uint16
	flush := func() {
		if len(cur) >= 8 {
			out = append(out, string(utf16.Decode(cur)))
		}
		cur = nil
	}
	for i := 0; i+1 < len(data); i += 2 {
		u := uint16(data[i]) | uint16(data[i+1])<<8
		if u >= 32 && u < 127 {
			cur = append(cur, u)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func commonRoots() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		return []string{
			`C:\Program Files (x86)\World of Warcraft`,
			`C:\Program Files\World of Warcraft`,
			`C:\World of Warcraft`,
			filepath.Join(home, "Games", "World of Warcraft"),
		}
	case "darwin":
		return []string{
			"/Applications/World of Warcraft",
			filepath.Join(home, "Applications", "World of Warcraft"),
		}
	default:
		return []string{
			filepath.Join(home, ".wine", "drive_c", "Program Files (x86)", "World of Warcraft"),
			filepath.Join(home, ".wine", "drive_c", "Program Files", "World of Warcraft"),
			filepath.Join(home, "Games", "World of Warcraft"),
		}
	}
}

func searchRoots() []string {
	home, _ := os.UserHomeDir()
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return nil
	}
	return []string{
		filepath.Join(home, ".steam", "steam", "steamapps", "compatdata"),
		filepath.Join(home, ".local", "share", "Steam", "steamapps", "compatdata"),
		filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam", "steamapps", "compatdata"),
		filepath.Join(home, "Games"),
		filepath.Join(home, ".local", "share", "lutris", "runners"),
		filepath.Join(home, ".local", "share", "bottles", "bottles"),
	}
}

func walk(root string, maxDepth, maxDirs int) string {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return ""
	}
	type node struct {
		path  string
		depth int
	}
	queue := []node{{root, 0}}
	seen := 0
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		seen++
		if seen > maxDirs {
			return ""
		}
		if dir := foreverDir(current.path); dir != "" {
			return dir
		}
		if current.depth >= maxDepth {
			continue
		}
		entries, err := os.ReadDir(current.path)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			name := entry.Name()
			if strings.HasPrefix(name, ".") || name == "node_modules" || name == "Cache" || name == "Data" {
				continue
			}
			queue = append(queue, node{filepath.Join(current.path, name), current.depth + 1})
		}
	}
	return ""
}
