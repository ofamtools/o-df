package main

import "testing"

// TestHelpWindowMoves opens ? through the real keymap and checks that j and
// G scroll it (its offset and drawn first line change).
func TestHelpWindowMoves(t *testing.T) {
	a, err := New(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	sh, initCmd := newShell(newUI(a, UIConfig{}))
	d := newDriver(sh, initCmd, 120, 20)
	d.keys("?")
	off := func() int { n, _ := modalData(sh.State, modalHelp).(int); return n }
	first := plain(sh.View().Content)
	if off() != 0 || len(sh.State.Modals) != 1 {
		t.Fatalf("? did not open help at the top:\n%s", first)
	}
	d.keys("j", "j", "j")
	if off() != 3 || plain(sh.View().Content) == first {
		t.Fatalf("j did not scroll help: offset %d", off())
	}
	d.keys("G")
	if off() < 4 {
		t.Fatalf("G did not scroll help to the end: offset %d", off())
	}
}
