package addon

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestEnsureInstallsAndDoesNotDowngrade(t *testing.T) {
	forever := filepath.Join(t.TempDir(), "_forever_")
	files := fstest.MapFS{
		"ForeverBattle.toc": {Data: []byte("## Version: 0.1.0\n")},
		"ForeverBattle.lua": {Data: []byte("print(1)\n")},
	}
	if err := Ensure(forever, files); err != nil {
		t.Fatal(err)
	}
	if Version(forever) != "0.1.0" {
		t.Fatalf("version %s", Version(forever))
	}
	newer := filepath.Join(forever, "Interface", "AddOns", "ForeverBattle", "ForeverBattle.toc")
	if err := os.WriteFile(newer, []byte("## Version: 0.2.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Ensure(forever, files); err != nil {
		t.Fatal(err)
	}
	if Version(forever) != "0.2.0" {
		t.Fatalf("downgraded to %s", Version(forever))
	}
}
