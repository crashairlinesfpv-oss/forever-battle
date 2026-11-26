package run

import (
	"sort"
	"time"

	"foreverbattle/internal/proto"
)

const gearQuiet = 4 * time.Second

// GearBuf collects slot lines into one snapshot per character.
type GearBuf struct {
	snaps map[string]*snap
	who   map[string]identity
}

type identity struct {
	class string
	level int
	zone  string
}

type snap struct {
	id      string
	name    string
	slots   map[int]proto.GearSlot
	updated time.Time
	queued  bool
}

func NewGearBuf() *GearBuf {
	return &GearBuf{
		snaps: map[string]*snap{},
		who:   map[string]identity{},
	}
}

func (g *GearBuf) Observe(msg proto.Msg, now time.Time, installID, launcher string) (proto.Event, bool) {
	switch msg.Op {
	case "H":
		g.note(msg)
		return proto.Event{
			V: 1, Kind: "hello", InstallID: installID, Launcher: launcher,
			Char: msg.Name, Class: msg.Class, Level: msg.Level, Zone: msg.Zone, TS: now.Unix(),
		}, true
	case "L", "T":
		g.note(msg)
		return proto.Event{
			V: 1, Kind: "level_up", ID: msg.ID, InstallID: installID, Launcher: launcher,
			Char: msg.Name, Class: msg.Class, Level: msg.Level, Zone: msg.Zone, TS: msg.TS,
			Test: msg.Op == "T",
		}, true
	case "C":
		g.snaps[msg.ID] = &snap{
			id: msg.ID, name: msg.Name, slots: map[int]proto.GearSlot{}, updated: now,
		}
	case "S":
		current := g.snaps[msg.ID]
		if current == nil {
			current = &snap{id: msg.ID, name: msg.Name, slots: map[int]proto.GearSlot{}}
			g.snaps[msg.ID] = current
		}
		current.name = msg.Name
		current.updated = now
		current.queued = false
		if msg.Item > 0 && msg.Slot > 0 {
			current.slots[msg.Slot] = proto.GearSlot{
				Slot: msg.Slot, Item: msg.Item, Name: msg.ItemName,
				Quality: msg.Quality, Ilvl: msg.Ilvl, Enchant: msg.Enchant,
			}
		}
	}
	return proto.Event{}, false
}

func (g *GearBuf) Flush(now time.Time, installID, launcher string) []proto.Event {
	var out []proto.Event
	for _, current := range g.snaps {
		if current.queued || now.Sub(current.updated) < gearQuiet {
			continue
		}
		current.queued = true
		who := g.who[current.name]
		slots := make([]proto.GearSlot, 0, len(current.slots))
		for _, slot := range current.slots {
			slots = append(slots, slot)
		}
		sort.Slice(slots, func(i, j int) bool { return slots[i].Slot < slots[j].Slot })
		out = append(out, proto.Event{
			V: 1, Kind: "gear", ID: current.id, InstallID: installID, Launcher: launcher,
			Char: current.name, Class: who.class, Level: who.level, Zone: who.zone,
			TS: now.Unix(), Gear: slots,
		})
	}
	return out
}

func (g *GearBuf) Ack(id string) {
	delete(g.snaps, id)
}

func (g *GearBuf) Fail(id string) {
	if current := g.snaps[id]; current != nil {
		current.queued = false
	}
}

func (g *GearBuf) note(msg proto.Msg) {
	if msg.Name == "" {
		return
	}
	g.who[msg.Name] = identity{class: msg.Class, level: msg.Level, zone: msg.Zone}
}
