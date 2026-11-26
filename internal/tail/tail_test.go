package tail

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReaderReturnsNewLines(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "WoWChatLog.txt")
	if err := os.WriteFile(path, []byte("first\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Reader{Path: path}
	lines, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "first" {
		t.Fatalf("%q", lines)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("seco"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	lines, err = r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 0 {
		t.Fatalf("partial line should wait, got %q", lines)
	}
	f, err = os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("nd\nthird\n"); err != nil {
		t.Fatal(err)
	}
	f.Close()
	lines, err = r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0] != "second" || lines[1] != "third" {
		t.Fatalf("%q", lines)
	}
}

func TestReaderResetsWhenFileShrinks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "log.txt")
	if err := os.WriteFile(path, []byte("abcdefghij\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Reader{Path: path}
	if _, err := r.Next(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("new\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lines, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0] != "new" {
		t.Fatalf("%q", lines)
	}
}
