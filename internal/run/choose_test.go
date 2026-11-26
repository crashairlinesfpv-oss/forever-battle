package run

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChooseForeverKeepsDetectionWhenDismissed(t *testing.T) {
	forever := makeForever(t)
	got := chooseForever(func(string, string) (string, bool) {
		return "", false
	}, forever)
	if got != forever {
		t.Fatalf("got %s", got)
	}
}

func TestChooseForeverAsksAgainUntilTheFolderContainsForever(t *testing.T) {
	forever := makeForever(t)
	other := t.TempDir()
	calls := 0
	got := chooseForever(func(string, string) (string, bool) {
		calls++
		if calls == 1 {
			return other, true
		}
		return filepath.Dir(forever), true
	}, "")
	if got != forever {
		t.Fatalf("got %s", got)
	}
	if calls != 2 {
		t.Fatalf("calls %d", calls)
	}
}

func makeForever(t *testing.T) string {
	t.Helper()
	forever := filepath.Join(t.TempDir(), "World of Warcraft", "_forever_")
	if err := os.MkdirAll(forever, 0o755); err != nil {
		t.Fatal(err)
	}
	return forever
}
