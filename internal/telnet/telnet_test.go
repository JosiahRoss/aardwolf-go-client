package telnet

import "testing"

func TestParser_DataAndEscapedIAC(t *testing.T) {
	p := NewParser()
	data, events, err := p.Feed([]byte("hi"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hi" || len(events) != 0 {
		t.Fatalf("got data=%q events=%d", string(data), len(events))
	}

	data, events, err = p.Feed([]byte{IAC, IAC})
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("expected 0 events, got %d", len(events))
	}
	if len(data) != 1 || data[0] != IAC {
		t.Fatalf("expected escaped IAC, got %v", data)
	}
}

func TestParser_CommandEvent(t *testing.T) {
	p := NewParser()
	data, events, err := p.Feed([]byte{IAC, WILL, OPT_GMCP})
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 0 {
		t.Fatalf("expected no data, got %v", data)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	ev := events[0]
	if ev.Type != EventCommand || ev.Command != WILL || ev.Option != OPT_GMCP {
		t.Fatalf("unexpected event: %#v", ev)
	}
}

func TestParser_Subnegotiation(t *testing.T) {
	p := NewParser()
	in := append([]byte{IAC, SB, OPT_GMCP}, []byte("char.status {\"x\":1}")...)
	in = append(in, IAC, SE)

	data, events, err := p.Feed(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) != 0 {
		t.Fatalf("expected no data, got %v", data)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	ev := events[0]
	if ev.Type != EventSubnegotiation || ev.SBOption != OPT_GMCP {
		t.Fatalf("unexpected event: %#v", ev)
	}
	if string(ev.SBData) != "char.status {\"x\":1}" {
		t.Fatalf("unexpected sb data: %q", string(ev.SBData))
	}
}
