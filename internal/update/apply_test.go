package update

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyInstallsMatchingZip(t *testing.T) {
	payload := zipBytes(t, map[string]string{
		"ForeverBattle/ForeverBattle.toc": "## Version: 0.2.0\n",
		"ForeverBattle/ForeverBattle.lua": "-- updated\n",
		"readme.txt":                      "ignore me\n",
	})
	sum := SHA256(payload)
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"addon":{"version":"0.2.0","url":"` + srv.URL + `/addon.zip","sha256":"` + sum + `","protocol":1}}`))
	})
	mux.HandleFunc("/addon.zip", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	})
	srv = httptest.NewServer(mux)
	defer srv.Close()

	forever := filepath.Join(t.TempDir(), "_forever_")
	version, changed, err := Apply(srv.Client(), srv.URL+"/manifest.json", forever)
	if err != nil {
		t.Fatal(err)
	}
	if !changed || version != "0.2.0" {
		t.Fatalf("changed=%v version=%s", changed, version)
	}
	data, err := os.ReadFile(filepath.Join(forever, "Interface", "AddOns", "ForeverBattle", "ForeverBattle.lua"))
	if err != nil || !strings.Contains(string(data), "updated") {
		t.Fatalf("lua %q %v", data, err)
	}
}

func TestWriteOffer(t *testing.T) {
	forever := filepath.Join(t.TempDir(), "_forever_")
	if err := WriteNotice(forever, "0.2.0", "Up to date.", "1"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(forever, "Interface", "AddOns", "ForeverBattle", "notice.lua"))
	if err != nil || !strings.Contains(string(data), `"0.2.0"`) || !strings.Contains(string(data), `Up to date.`) {
		t.Fatalf("notice %q %v", data, err)
	}
	if err := WriteNotice(forever, "", "", ""); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(filepath.Join(forever, "Interface", "AddOns", "ForeverBattle", "notice.lua"))
	if err != nil || strings.Contains(string(data), "0.2.0") {
		t.Fatalf("cleared notice %q %v", data, err)
	}
}

func TestApplyRejectsBadHash(t *testing.T) {
	payload := zipBytes(t, map[string]string{"ForeverBattle.lua": "-- no\n", "ForeverBattle.toc": "## Version: 9.0.0\n"})
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"addon":{"version":"9.0.0","url":"` + srv.URL + `/addon.zip","sha256":"deadbeef","protocol":1}}`))
	})
	mux.HandleFunc("/addon.zip", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(payload) })
	srv = httptest.NewServer(mux)
	defer srv.Close()
	forever := filepath.Join(t.TempDir(), "_forever_")
	_, _, err := Apply(srv.Client(), srv.URL+"/manifest.json", forever)
	if err == nil || !strings.Contains(err.Error(), "hash") {
		t.Fatal(err)
	}
}

func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, contents := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
