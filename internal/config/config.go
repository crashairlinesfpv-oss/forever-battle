package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
)

func DataDir() string {
	if dir := os.Getenv("BATTLE_HOME"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	switch runtime.GOOS {
	case "windows":
		local := os.Getenv("LOCALAPPDATA")
		if local == "" {
			local = home
		}
		return filepath.Join(local, "ForeverBattle")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Forever Battle")
	default:
		return filepath.Join(home, ".local", "share", "forever-battle")
	}
}

type File struct {
	InstallID   string           `json:"install_id"`
	WowDir      string           `json:"wow_dir"`
	APIURL      string           `json:"api_url"`
	ManifestURL string           `json:"manifest_url"`
	LogOffset   int64            `json:"log_offset"`
	Allowed     bool             `json:"allowed"`
	Welcomed    bool             `json:"welcomed"`
	SentIDs     []string         `json:"sent_ids"`
	HelloAt     map[string]int64 `json:"hello_at,omitempty"`
	path        string
}

func Load() (*File, error) {
	dir := DataDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	cfg := &File{path: filepath.Join(dir, "config.json"), HelloAt: map[string]int64{}}
	data, err := os.ReadFile(cfg.path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if cfg.HelloAt == nil {
		cfg.HelloAt = map[string]int64{}
	}
	cfg.path = filepath.Join(dir, "config.json")
	return cfg, nil
}

func (f *File) Save() error {
	if len(f.SentIDs) > 300 {
		f.SentIDs = f.SentIDs[len(f.SentIDs)-300:]
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, f.path)
}

func (f *File) Remember(id string) {
	if id == "" {
		return
	}
	for _, existing := range f.SentIDs {
		if existing == id {
			return
		}
	}
	f.SentIDs = append(f.SentIDs, id)
}

func (f *File) HasSent(id string) bool {
	for _, existing := range f.SentIDs {
		if existing == id {
			return true
		}
	}
	return false
}
