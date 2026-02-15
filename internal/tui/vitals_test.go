package tui

import "testing"

func TestApplyCharVitals_FlatKeys(t *testing.T) {
	m := NewModel(ModelConfig{Addr: "test", AutoConnect: false})
	m.applyCharVitals(map[string]any{
		"hp":      float64(10),
		"maxhp":   float64(20),
		"mana":    float64(3),
		"maxmana": float64(9),
		"moves":   float64(7),
		"maxmoves": float64(8),
	})
	if m.hpCur != 10 || m.hpMax != 20 {
		t.Fatalf("hp got %d/%d", m.hpCur, m.hpMax)
	}
	if m.mnCur != 3 || m.mnMax != 9 {
		t.Fatalf("mn got %d/%d", m.mnCur, m.mnMax)
	}
	if m.mvCur != 7 || m.mvMax != 8 {
		t.Fatalf("mv got %d/%d", m.mvCur, m.mvMax)
	}
}

func TestApplyCharVitals_Nested(t *testing.T) {
	m := NewModel(ModelConfig{Addr: "test", AutoConnect: false})
	m.applyCharVitals(map[string]any{
		"hp": map[string]any{"cur": float64(1), "max": float64(2)},
		"mana": map[string]any{"current": float64(4), "maximum": float64(5)},
		"moves": map[string]any{"cur": float64(6), "max": float64(7)},
	})
	if m.hpCur != 1 || m.hpMax != 2 {
		t.Fatalf("hp got %d/%d", m.hpCur, m.hpMax)
	}
	if m.mnCur != 4 || m.mnMax != 5 {
		t.Fatalf("mn got %d/%d", m.mnCur, m.mnMax)
	}
	if m.mvCur != 6 || m.mvMax != 7 {
		t.Fatalf("mv got %d/%d", m.mvCur, m.mvMax)
	}
}

func TestApplyCharVitals_SlashPair(t *testing.T) {
	m := NewModel(ModelConfig{Addr: "test", AutoConnect: false})
	m.applyCharVitals(map[string]any{
		"hp":    "10/20",
		"mana":  "3/9",
		"moves": "7/8",
	})
	if m.hpCur != 10 || m.hpMax != 20 {
		t.Fatalf("hp got %d/%d", m.hpCur, m.hpMax)
	}
	if m.mnCur != 3 || m.mnMax != 9 {
		t.Fatalf("mn got %d/%d", m.mnCur, m.mnMax)
	}
	if m.mvCur != 7 || m.mvMax != 8 {
		t.Fatalf("mv got %d/%d", m.mvCur, m.mvMax)
	}
}
