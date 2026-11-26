package update

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Manifest struct {
	Addon struct {
		Version  string `json:"version"`
		URL      string `json:"url"`
		SHA256   string `json:"sha256"`
		Protocol int    `json:"protocol"`
	} `json:"addon"`
	Launcher struct {
		Version  string `json:"version"`
		Protocol int    `json:"protocol"`
	} `json:"launcher"`
}

// Apply downloads the addon zip when the manifest is newer and the hash matches.
// It returns the installed version and whether files changed.
func Apply(client *http.Client, manifestURL, foreverDir string) (string, bool, error) {
	if manifestURL == "" || foreverDir == "" {
		return "", false, nil
	}
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := client.Get(manifestURL)
	if err != nil {
		return "", false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", false, fmt.Errorf("manifest status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", false, err
	}
	var manifest Manifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		return "", false, err
	}
	if manifest.Addon.Protocol > 1 {
		return "", false, fmt.Errorf("addon protocol %d needs a newer launcher", manifest.Addon.Protocol)
	}
	dest := filepath.Join(foreverDir, "Interface", "AddOns", "ForeverBattle")
	installed := versionFile(filepath.Join(dest, "ForeverBattle.toc"))
	if !Newer(manifest.Addon.Version, installed) {
		return installed, false, nil
	}
	zipResp, err := client.Get(manifest.Addon.URL)
	if err != nil {
		return installed, false, err
	}
	defer zipResp.Body.Close()
	if zipResp.StatusCode != http.StatusOK {
		return installed, false, fmt.Errorf("addon zip status %s", zipResp.Status)
	}
	payload, err := io.ReadAll(io.LimitReader(zipResp.Body, 2<<20))
	if err != nil {
		return installed, false, err
	}
	if got := SHA256(payload); !strings.EqualFold(got, manifest.Addon.SHA256) {
		return installed, false, fmt.Errorf("addon hash mismatch")
	}
	if err := writeAddonZip(dest, payload); err != nil {
		return installed, false, err
	}
	return manifest.Addon.Version, true, nil
}

func writeAddonZip(dest string, payload []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	wrote := 0
	for _, file := range reader.File {
		base := filepath.Base(file.Name)
		if base != "ForeverBattle.toc" && base != "ForeverBattle.lua" {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(io.LimitReader(rc, 1<<20))
		rc.Close()
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dest, base), data, 0o644); err != nil {
			return err
		}
		wrote++
	}
	if wrote == 0 {
		return fmt.Errorf("zip has no addon files")
	}
	return nil
}

func versionFile(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if strings.HasPrefix(line, "## Version:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "## Version:"))
		}
	}
	return ""
}
