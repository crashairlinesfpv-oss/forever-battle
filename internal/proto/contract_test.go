package proto

import (
	"encoding/json"
	"os"
	"testing"
)

func TestLevelFixture(t *testing.T) {
	var ev Event
	if err := json.Unmarshal(readFixture(t, "v1-level.json"), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.V != 1 || ev.Kind != "level_up" || ev.Char != "Mira" || ev.Level != 24 || ev.Zone != "Redridge Mountains" {
		t.Fatalf("%+v", ev)
	}
}

func TestGearFixture(t *testing.T) {
	var ev Event
	if err := json.Unmarshal(readFixture(t, "v1-gear.json"), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Kind != "gear" || len(ev.Gear) != 2 || ev.Gear[1].Enchant != 2564 {
		t.Fatalf("%+v", ev)
	}
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../protocol/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}
