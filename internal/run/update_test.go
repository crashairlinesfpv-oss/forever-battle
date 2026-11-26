package run

import "testing"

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
