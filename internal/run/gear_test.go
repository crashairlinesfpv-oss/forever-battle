package run

import (
	"testing"
	"time"

	"foreverbattle/internal/proto"
)

func TestGearFlushesAfterQuiet(t *testing.T) {
	buf := NewGearBuf()
	now := time.Unix(1_000, 0)
	if _, ok := buf.Observe(proto.Msg{Op: "H", Name: "Mira", Class: "WARRIOR", Level: 24, Zone: "Redridge"}, now, "inst", "0.1.0"); !ok {
		t.Fatal("hello should emit")
	}
	buf.Observe(proto.Msg{Op: "C", ID: "snap", Name: "Mira"}, now, "inst", "0.1.0")
	buf.Observe(proto.Msg{
		Op: "S", ID: "snap", Name: "Mira", Slot: 1, Item: 19019,
		Quality: 4, Ilvl: 80, ItemName: "Crown",
	}, now.Add(time.Second), "inst", "0.1.0")
	if got := buf.Flush(now.Add(2*time.Second), "inst", "0.1.0"); len(got) != 0 {
		t.Fatal("flushed too early")
	}
	got := buf.Flush(now.Add(6*time.Second), "inst", "0.1.0")
	if len(got) != 1 {
		t.Fatalf("got %d events", len(got))
	}
	ev := got[0]
	if ev.Kind != "gear" || ev.Class != "WARRIOR" || ev.Level != 24 || len(ev.Gear) != 1 || ev.Gear[0].Name != "Crown" {
		t.Fatalf("%+v", ev)
	}
	if again := buf.Flush(now.Add(20*time.Second), "inst", "0.1.0"); len(again) != 0 {
		t.Fatal("flushed twice")
	}
}

func TestLevelAndTest(t *testing.T) {
	buf := NewGearBuf()
	ev, ok := buf.Observe(proto.Msg{
		Op: "T", ID: "t1", Name: "Mira", Class: "MAGE", Level: 10, Zone: "Elwynn", TS: 50,
	}, time.Unix(50, 0), "inst", "0.1.0")
	if !ok || !ev.Test || ev.Kind != "level_up" || ev.Level != 10 {
		t.Fatalf("%+v", ev)
	}
}
