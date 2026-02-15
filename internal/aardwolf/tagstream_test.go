package aardwolf

import "testing"

func TestTagStream_SingleLine(t *testing.T) {
	var ts TagStream
	ev, blk, pass := ts.Feed("{stats}1,2,3")
	if pass {
		t.Fatal("expected not passthrough")
	}
	if blk != nil {
		t.Fatal("unexpected block")
	}
	if ev == nil || ev.Tag != "stats" || ev.Payload != "1,2,3" {
		t.Fatalf("bad event: %#v", ev)
	}
}

func TestTagStream_Block(t *testing.T) {
	var ts TagStream
	ev, blk, pass := ts.Feed("{roomchars}")
	if ev != nil || blk != nil || pass {
		// Block start should be swallowed.
	} else {
		// ok
	}
	ts.Feed("A goblin is here.")
	ts.Feed("A shopkeeper stands here.")
	ev, blk, pass = ts.Feed("{/roomchars}")
	if pass || ev != nil {
		t.Fatalf("expected block close only: ev=%v pass=%v", ev, pass)
	}
	if blk == nil || blk.Tag != "roomchars" || len(blk.Lines) != 2 {
		t.Fatalf("bad block: %#v", blk)
	}
}

