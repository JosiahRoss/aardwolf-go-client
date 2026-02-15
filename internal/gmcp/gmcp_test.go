package gmcp

import "testing"

func TestParse_Empty(t *testing.T) {
	m := Parse(nil)
	if m.Module != "" || m.Raw != "" || m.JSON != nil {
		t.Fatalf("unexpected: %#v", m)
	}
}

func TestParse_ModuleOnly(t *testing.T) {
	m := Parse([]byte("char.status"))
	if m.Module != "char.status" || m.Raw != "" {
		t.Fatalf("unexpected: %#v", m)
	}
}

func TestParse_JSON(t *testing.T) {
	m := Parse([]byte("char.status {\"level\":41}"))
	if m.Module != "char.status" {
		t.Fatalf("module: %#v", m)
	}
	if m.Raw == "" || m.JSON == nil {
		t.Fatalf("expected json, got %#v", m)
	}
}
