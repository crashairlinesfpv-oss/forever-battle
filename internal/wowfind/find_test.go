package wowfind

import (
	"os"
	"path/filepath"
	"testing"
	"unicode/utf16"
)

func TestResolveAcceptsGameFolderAndAddonFolder(t *testing.T) {
	root := t.TempDir()
	forever := filepath.Join(root, "World of Warcraft", "_forever_")
	addons := filepath.Join(forever, "Interface", "AddOns")
	if err := os.MkdirAll(addons, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Resolve(filepath.Join(root, "World of Warcraft")); got != forever {
		t.Fatalf("game folder: %s", got)
	}
	if got := Resolve(addons); got != forever {
		t.Fatalf("addons folder: %s", got)
	}
	if got := Resolve(filepath.Join(root, "other")); got != "" {
		t.Fatalf("other folder: %s", got)
	}
}

func TestFindForeverDirectory(t *testing.T) {
	root := t.TempDir()
	forever := filepath.Join(root, "World of Warcraft", "_forever_")
	if err := os.MkdirAll(forever, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Find([]string{filepath.Join(root, "World of Warcraft")}); got != forever {
		t.Fatalf("got %s", got)
	}
	if got := Find([]string{forever}); got != forever {
		t.Fatalf("got %s", got)
	}
}

func TestWalkFindsNestedForever(t *testing.T) {
	root := t.TempDir()
	forever := filepath.Join(root, "compatdata", "123", "pfx", "drive_c", "World of Warcraft", "_forever_")
	if err := os.MkdirAll(forever, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := walk(root, 8, 4000); got != forever {
		t.Fatalf("got %s", got)
	}
}

func TestProductDBUTF16Path(t *testing.T) {
	text := `D:\Games\World of Warcraft`
	encoded := utf16.Encode([]rune(text))
	raw := make([]byte, len(encoded)*2)
	for i, u := range encoded {
		raw[i*2] = byte(u)
		raw[i*2+1] = byte(u >> 8)
	}
	raw = append([]byte{0x01, 0x02}, raw...)
	paths := pathsInProductDB(raw)
	if len(paths) != 1 || paths[0] != text {
		t.Fatalf("%q", paths)
	}
}
