package proto

import "testing"

func TestExtractLevelFromChatLog(t *testing.T) {
	line := "11/26 18:46:12.123  To Mira: FB1|L|abc|1764180000|Mira|WARRIOR|24|Redridge Mountains"
	msg, ok := Extract(line)
	if !ok {
		t.Fatal("expected a message")
	}
	if msg.Op != "L" || msg.ID != "abc" || msg.Name != "Mira" || msg.Class != "WARRIOR" || msg.Level != 24 {
		t.Fatalf("%+v", msg)
	}
	if msg.Zone != "Redridge Mountains" || msg.TS != 1764180000 {
		t.Fatalf("%+v", msg)
	}
}

func TestExtractGearSlotKeepsItemName(t *testing.T) {
	line := `FB1|S|abc|Mira|1|19019|4|80|2564|Crown of the Firelord`
	msg, ok := Extract(line)
	if !ok {
		t.Fatal("expected a message")
	}
	if msg.Slot != 1 || msg.Item != 19019 || msg.Quality != 4 || msg.Ilvl != 80 || msg.Enchant != 2564 {
		t.Fatalf("%+v", msg)
	}
	if msg.ItemName != "Crown of the Firelord" {
		t.Fatal(msg.ItemName)
	}
}

func TestExtractHelloAndUpdate(t *testing.T) {
	hello, ok := Extract("FB1|H|0.1.0|Mira|MAGE|10|Elwynn Forest")
	if !ok || hello.Version != "0.1.0" || hello.Class != "MAGE" || hello.Level != 10 || hello.Zone != "Elwynn Forest" {
		t.Fatalf("%+v", hello)
	}
	up, ok := Extract("noise FB1|U|0.1.0")
	if !ok || up.Op != "U" || up.Version != "0.1.0" || up.ID != "" {
		t.Fatalf("%+v", up)
	}
	withID, ok := Extract("FB1|U|0.1.0|abc")
	if !ok || withID.Version != "0.1.0" || withID.ID != "abc" {
		t.Fatalf("%+v", withID)
	}
}

func TestExtractCaretChatLine(t *testing.T) {
	line := "11/27 01:55:00.000  Crash Airlines FB1^T^abc^1795736112^Crash Airlines^HUNTER^29^Duskwood"
	msg, ok := Extract(line)
	if !ok {
		t.Fatal("expected a message")
	}
	if msg.Op != "T" || msg.ID != "abc" || msg.Name != "Crash Airlines" || msg.Class != "HUNTER" || msg.Level != 29 {
		t.Fatalf("%+v", msg)
	}
	if msg.Zone != "Duskwood" || msg.TS != 1795736112 {
		t.Fatalf("%+v", msg)
	}
}

func TestExtractIgnoresUnknown(t *testing.T) {
	if _, ok := Extract("hello"); ok {
		t.Fatal("plain text is not a battle line")
	}
	if _, ok := Extract("FB1|Z|nope"); ok {
		t.Fatal("unknown op should be ignored")
	}
}
