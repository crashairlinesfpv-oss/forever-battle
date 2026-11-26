package run

import "testing"

func TestFindLines(t *testing.T) {
	text := "ForeverBattleDB = {\n[\"lines\"] = {\n\"FB1|L|abc|1|Mira|WARRIOR|2|Elwynn\",\n},\n}\n"
	got := findLines(text)
	if len(got) != 1 || got[0] != "FB1|L|abc|1|Mira|WARRIOR|2|Elwynn" {
		t.Fatalf("%q", got)
	}
}
