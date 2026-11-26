package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"foreverbattle/internal/addon"
	"foreverbattle/internal/autostart"
	"foreverbattle/internal/config"
	"foreverbattle/internal/notify"
	"foreverbattle/internal/pick"
	"foreverbattle/internal/run"
	"foreverbattle/internal/single"
)

//go:embed all:addon
var addonFS embed.FS

var (
	defaultAPI      = "http://127.0.0.1:8787"
	defaultManifest = ""
	Version         = "0.1.0"
)

func main() {
	apiFlag := flag.String("api", "", "bot URL")
	wowFlag := flag.String("wow-dir", "", "path to the _forever_ folder")
	manifestFlag := flag.String("manifest", "", "addon manifest URL")
	devFlag := flag.Bool("dev", false, "do not install or register startup")
	versionFlag := flag.Bool("version", false, "print the version")
	flag.Parse()
	if *versionFlag {
		fmt.Println(Version)
		return
	}

	dev := *devFlag || os.Getenv("BATTLE_DEV") == "1" || runningFromGo()
	if !dev && relocate() {
		return
	}
	if err := os.MkdirAll(config.DataDir(), 0o755); err != nil {
		log.Fatal(err)
	}
	logFile := openLog(filepath.Join(config.DataDir(), "forever-battle.log"))
	if logFile != os.Stderr {
		defer logFile.Close()
	}
	log.SetOutput(io.MultiWriter(os.Stderr, logFile))

	lock, err := single.Acquire(filepath.Join(config.DataDir(), "forever-battle.lock"))
	if err != nil {
		log.Print(err)
		return
	}
	defer lock.Release()

	exe, _ := os.Executable()
	if !dev {
		if err := autostart.Install(exe); err != nil {
			log.Printf("startup: %v", err)
		}
	}

	files, err := fs.Sub(addonFS, "addon")
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if !cfg.Welcomed && !dev {
		notify.Notify("Forever Battle", "Forever Battle is running. Restart WoW once. After that it stays running on its own.")
		cfg.Welcomed = true
		if err := cfg.Save(); err != nil {
			log.Printf("save: %v", err)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	err = run.Loop(ctx, run.Options{
		API:         firstNonEmpty(*apiFlag, os.Getenv("BATTLE_API"), cfg.APIURL, readAPIFile(exe), defaultAPI),
		ManifestURL: firstNonEmpty(*manifestFlag, os.Getenv("BATTLE_MANIFEST"), cfg.ManifestURL, defaultManifest),
		WowDir:      *wowFlag,
		Version:     Version,
		Addon:       func(dir string) error { return addon.Ensure(dir, files) },
		Pick:        pick.Folder,
	})
	if err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}

func relocate() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if err := os.MkdirAll(config.DataDir(), 0o755); err != nil {
		log.Fatal(err)
	}
	target := filepath.Join(config.DataDir(), binName())
	if samePath(exe, target) {
		return false
	}
	if err := copyFile(exe, target); err != nil {
		log.Fatal(err)
	}
	cmd := exec.Command(target, os.Args[1:]...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Start(); err != nil {
		log.Fatal(err)
	}
	return true
}

func binName() string {
	if runtime.GOOS == "windows" {
		return "forever-battle.exe"
	}
	return "forever-battle"
}

func runningFromGo() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return strings.Contains(exe, "go-build")
}

func samePath(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return aa == bb
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func openLog(path string) *os.File {
	if info, err := os.Stat(path); err == nil && info.Size() > 1<<20 {
		_ = os.Rename(path, path+".1")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return os.Stderr
	}
	return file
}

func readAPIFile(exe string) string {
	data, err := os.ReadFile(filepath.Join(filepath.Dir(exe), "api.txt"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			return value
		}
	}
	return ""
}
