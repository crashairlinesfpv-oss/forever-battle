package run

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"foreverbattle/internal/addon"
	"foreverbattle/internal/config"
	"foreverbattle/internal/notify"
	"foreverbattle/internal/proto"
	"foreverbattle/internal/tail"
	"foreverbattle/internal/update"
	"foreverbattle/internal/wowfind"
)

type Options struct {
	API         string
	ManifestURL string
	WowDir      string
	Version     string
	Addon       func(foreverDir string) error
	// Pick asks the user for the World of Warcraft folder. The suggested path may be empty.
	Pick func(suggested, instructions string) (string, bool)
}

type app struct {
	opt        Options
	cfg        *config.File
	client     *http.Client
	gear       *GearBuf
	queue      *diskQueue
	reader     tail.Reader
	svSeen     map[string]time.Time
	host       string
	nextEnroll time.Time
	nextUpdate time.Time
	nextSearch time.Time
	nextSave   time.Time
	updateNote bool
	offerNote  bool
	toldWait   bool
	askedPick  bool
}

func Loop(ctx context.Context, opt Options) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if opt.WowDir != "" {
		cfg.WowDir = opt.WowDir
	}
	if opt.API != "" {
		cfg.APIURL = strings.TrimRight(opt.API, "/")
	}
	if opt.ManifestURL != "" {
		cfg.ManifestURL = opt.ManifestURL
	}
	if cfg.InstallID == "" {
		cfg.InstallID = newInstallID()
	}
	host, _ := os.Hostname()
	a := &app{
		opt:    opt,
		cfg:    cfg,
		client: &http.Client{Timeout: 20 * time.Second},
		gear:   NewGearBuf(),
		queue:  loadQueue(config.DataDir()),
		svSeen: map[string]time.Time{},
		host:   host,
	}
	if err := cfg.Save(); err != nil {
		return err
	}
	log.Printf("forever battle %s, api %s, install %s", opt.Version, cfg.APIURL, cfg.InstallID)
	if strings.Contains(cfg.APIURL, "127.0.0.1") || strings.Contains(cfg.APIURL, "localhost") {
		log.Print("this build talks to localhost; set the Cloudflare URL before sharing it")
	}
	defer a.cfg.Save()

	tick := time.NewTicker(1500 * time.Millisecond)
	defer tick.Stop()
	a.scan()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			a.scan()
			a.read()
			a.flushGear()
			a.enroll(ctx)
			a.send(ctx)
			a.maybeUpdate(ctx, false)
			a.save(false)
		}
	}
}

func (a *app) scan() {
	current := wowfind.Resolve(a.cfg.WowDir)
	if current != "" && time.Now().Before(a.nextSearch) {
		return
	}
	found := wowfind.Find([]string{a.cfg.WowDir})
	if current == "" && !a.askedPick {
		a.askedPick = true
		if chosen := chooseForever(a.opt.Pick, found); chosen != "" {
			found = chosen
		}
	}
	a.nextSearch = time.Now().Add(5 * time.Minute)
	if found == "" {
		log.Print("WoW Forever was not found. It will be checked again")
		return
	}
	if found != a.cfg.WowDir {
		log.Printf("WoW Forever: %s", found)
		if a.cfg.WowDir != "" {
			a.cfg.LogOffset = 0
		}
		a.cfg.WowDir = found
		a.reader = tail.Reader{Path: filepath.Join(found, "Logs", "WoWChatLog.txt"), Offset: a.cfg.LogOffset}
	} else if a.reader.Path == "" {
		a.reader = tail.Reader{Path: filepath.Join(found, "Logs", "WoWChatLog.txt"), Offset: a.cfg.LogOffset}
	}
	if a.opt.Addon != nil {
		if err := a.opt.Addon(found); err != nil {
			log.Printf("addon install: %v", err)
		}
	}
}

func chooseForever(pick func(suggested, instructions string) (string, bool), detected string) string {
	if pick == nil {
		return detected
	}
	suggested := detected
	instructions := "Choose the World of Warcraft folder, or the _forever_ folder inside it."
	if detected != "" {
		instructions = "The selected folder is the one Forever Battle found. Choose it, or browse to the right one."
	}
	for {
		chosen, ok := pick(suggested, instructions)
		if !ok {
			if detected != "" {
				log.Print("keeping the detected World of Warcraft folder")
			}
			return detected
		}
		if dir := wowfind.Resolve(chosen); dir != "" {
			return dir
		}
		log.Printf("that folder does not contain _forever_: %s", chosen)
		suggested = chosen
		instructions = "That folder does not contain _forever_. Choose the World of Warcraft folder, or the _forever_ folder inside it."
	}
}

func (a *app) read() {
	if a.cfg.WowDir == "" {
		return
	}
	lines, err := a.reader.Next()
	if err != nil {
		log.Printf("chat log: %v", err)
	}
	for _, line := range lines {
		a.ingest(line, false)
	}
	for _, line := range changedSavedLines(a.cfg.WowDir, a.svSeen) {
		a.ingest(line, true)
	}
}

func (a *app) ingest(line string, fromSaved bool) {
	msg, ok := proto.Extract(line)
	if !ok {
		return
	}
	if msg.Op == "U" {
		if !acceptUpdate(fromSaved, msg.ID, a.cfg.HasSent) {
			return
		}
		if msg.ID != "" {
			a.cfg.Remember("update:" + msg.ID)
		}
		a.maybeUpdate(context.Background(), true)
		return
	}
	if msg.Op == "C" || msg.Op == "S" {
		return
	}
	ev, emit := a.gear.Observe(msg, time.Now(), a.cfg.InstallID, a.opt.Version)
	if !emit {
		return
	}
	if ev.Char == "" || (ev.Kind == "level_up" && ev.Level < 1) {
		return
	}
	if ev.ID == "" {
		ev.ID = hashPayload(line)
	}
	if a.cfg.HasSent(ev.ID) || a.queue.Has(ev.ID) {
		return
	}
	a.queue.Add(ev)
}

func (a *app) flushGear() {
	// Gear snapshots are not posted in this version.
}

func (a *app) enroll(ctx context.Context) {
	if a.cfg.Allowed || time.Now().Before(a.nextEnroll) {
		return
	}
	a.nextEnroll = time.Now().Add(20 * time.Second)
	ev := proto.Event{
		V: 1, Kind: "enroll", InstallID: a.cfg.InstallID,
		TS: time.Now().Unix(), Launcher: a.opt.Version, Host: a.host,
	}
	status, body, err := postEvent(ctx, a.client, a.cfg.APIURL, ev)
	if err != nil || status == outcomeRetry {
		log.Printf("enroll: %v", err)
		return
	}
	if status == outcomeOK {
		a.cfg.Allowed = body.Allowed
		if body.Allowed {
			log.Print("this computer is allowed")
		} else if !a.toldWait {
			log.Print("waiting for /allow in Telegram")
			a.toldWait = true
		}
	}
}

func (a *app) send(ctx context.Context) {
	if !a.cfg.Allowed || len(a.queue.items) == 0 {
		return
	}
	sent := 0
	for sent < 10 && len(a.queue.items) > 0 {
		ev := a.queue.items[0]
		if ev.Kind == "gear" {
			a.queue.Drop(ev.ID)
			a.gear.Ack(ev.ID)
			continue
		}
		status, _, err := postEvent(ctx, a.client, a.cfg.APIURL, ev)
		switch status {
		case outcomeOK:
			a.cfg.Remember(ev.ID)
			a.queue.Drop(ev.ID)
			a.gear.Ack(ev.ID)
			log.Printf("sent %s %s %d", ev.Kind, ev.Char, ev.Level)
		case outcomeDrop:
			log.Printf("dropping %s %s: %v", ev.Kind, ev.Char, err)
			a.queue.Drop(ev.ID)
			a.gear.Ack(ev.ID)
		case outcomeDenied:
			a.cfg.Allowed = false
			a.nextEnroll = time.Now().Add(20 * time.Second)
			log.Print("the bot is waiting for /allow again")
			return
		default:
			if err != nil {
				log.Printf("send: %v", err)
			}
			return
		}
		sent++
	}
}

type updateAction int

const (
	updateClear updateAction = iota
	updateApply
	updateOffer
)

// acceptUpdate reports whether this update request should run.
// A saved line needs an id so a later reload does not request it again.
func acceptUpdate(fromSaved bool, id string, seen func(string) bool) bool {
	if id == "" {
		return !fromSaved
	}
	return !seen("update:" + id)
}

// decideUpdate applies a download when the player asked or the game is closed.
// While the game is open, the new version is only recorded for the login message.
func decideUpdate(newer, force, gameOpen bool) updateAction {
	if !newer {
		return updateClear
	}
	if force || !gameOpen {
		return updateApply
	}
	return updateOffer
}

func (a *app) maybeUpdate(_ context.Context, now bool) {
	if a.cfg.WowDir == "" {
		return
	}
	if !now && time.Now().Before(a.nextUpdate) {
		return
	}
	a.nextUpdate = time.Now().Add(30 * time.Minute)
	if a.cfg.ManifestURL == "" {
		if now || !a.updateNote {
			log.Print("addon updates are not configured")
			a.updateNote = true
		}
		return
	}
	manifest, err := update.Fetch(a.client, a.cfg.ManifestURL)
	if err != nil {
		log.Printf("update: %v", err)
		if now {
			a.reportUpdate("", "Update failed.", true)
		}
		return
	}
	installed := addon.Version(a.cfg.WowDir)
	switch decideUpdate(update.Newer(manifest.Addon.Version, installed), now, wowfind.GameOpen()) {
	case updateApply:
		version, changed, err := update.Apply(a.client, a.cfg.ManifestURL, a.cfg.WowDir)
		if err != nil {
			log.Printf("update: %v", err)
			if now {
				a.reportUpdate("", "Update failed.", true)
			}
			return
		}
		a.offerNote = false
		if changed {
			log.Printf("addon updated to %s; reload the UI in game", version)
			a.reportUpdate("", "Update completed.", true)
		} else if now {
			log.Printf("addon is current (%s)", addon.Version(a.cfg.WowDir))
			a.reportUpdate("", "Up to date.", true)
		} else {
			a.reportUpdate("", "", false)
		}
	case updateOffer:
		if now || !a.offerNote {
			log.Printf("addon %s is available; it shows in game after a reload", manifest.Addon.Version)
			a.offerNote = true
		}
		a.reportUpdate(manifest.Addon.Version, "", false)
	default:
		a.offerNote = false
		if now {
			log.Printf("addon is current (%s)", installed)
			a.reportUpdate("", "Up to date.", true)
		} else {
			a.reportUpdate("", "", false)
		}
	}
}

func (a *app) reportUpdate(offer, report string, tell bool) {
	reportID := ""
	if tell && report != "" {
		reportID = strconv.FormatInt(time.Now().UnixNano(), 10)
		log.Printf("update result: %s", report)
		notify.Notify("Forever Battle", report+" Reload the UI to see it in chat.")
	}
	if err := update.WriteNotice(a.cfg.WowDir, offer, report, reportID); err != nil {
		log.Printf("update: %v", err)
	}
}

func (a *app) save(force bool) {
	if a.reader.Path != "" && a.reader.Offset != a.cfg.LogOffset {
		a.cfg.LogOffset = a.reader.Offset
		force = true
	}
	if !force && time.Now().Before(a.nextSave) {
		return
	}
	a.nextSave = time.Now().Add(5 * time.Second)
	if err := a.cfg.Save(); err != nil {
		log.Printf("save: %v", err)
	}
}

type outcome int

const (
	outcomeRetry outcome = iota
	outcomeOK
	outcomeDrop
	outcomeDenied
)

type apiBody struct {
	OK      bool   `json:"ok"`
	Allowed bool   `json:"allowed"`
	Error   string `json:"error"`
}

func postEvent(ctx context.Context, client *http.Client, api string, ev proto.Event) (outcome, apiBody, error) {
	var body apiBody
	if api == "" {
		return outcomeRetry, body, fmt.Errorf("no api url")
	}
	data, err := json.Marshal(ev)
	if err != nil {
		return outcomeDrop, body, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, api+"/event", bytes.NewReader(data))
	if err != nil {
		return outcomeRetry, body, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "ForeverBattle/"+ev.Launcher)
	resp, err := client.Do(req)
	if err != nil {
		return outcomeRetry, body, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 32<<10))
	_ = json.Unmarshal(raw, &body)
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusNoContent:
		return outcomeOK, body, nil
	case http.StatusBadRequest, http.StatusRequestEntityTooLarge:
		return outcomeDrop, body, fmt.Errorf("status %d: %s", resp.StatusCode, body.Error)
	case http.StatusForbidden, http.StatusUnauthorized:
		return outcomeDenied, body, nil
	default:
		return outcomeRetry, body, fmt.Errorf("status %d: %s", resp.StatusCode, body.Error)
	}
}

func hashPayload(line string) string {
	i := strings.Index(line, "FB1|")
	payload := line
	if i >= 0 {
		payload = strings.TrimSpace(line[i:])
	}
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:8])
}

func newInstallID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return hex.EncodeToString(buf)
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", buf[0:4], buf[4:6], buf[6:8], buf[8:10], buf[10:16])
}
