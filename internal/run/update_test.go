package run

import "testing"

func TestAcceptUpdateOnceFromSavedLines(t *testing.T) {
	seen := map[string]bool{}
	remembered := func(id string) bool { return seen[id] }
	if !acceptUpdate(false, "", remembered) {
		t.Fatal("a live request with no id should run")
	}
	if acceptUpdate(true, "", remembered) {
		t.Fatal("an old saved request with no id should not run again")
	}
	if !acceptUpdate(true, "abc", remembered) {
		t.Fatal("a new saved request should run")
	}
	seen["update:abc"] = true
	if acceptUpdate(true, "abc", remembered) {
		t.Fatal("the same saved request should run once")
	}
}

func TestDecideUpdateLeavesTheGameAlone(t *testing.T) {
	if decideUpdate(true, false, true) != updateOffer {
		t.Fatal("open game should keep the notice")
	}
	if decideUpdate(true, true, true) != updateApply {
		t.Fatal("a player request should install")
	}
	if decideUpdate(true, false, false) != updateApply {
		t.Fatal("a closed game should install")
	}
	if decideUpdate(false, true, false) != updateClear {
		t.Fatal("current addon should clear the notice")
	}
}
