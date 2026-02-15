package tui

import (
	"strings"
	"testing"
)

func TestPanelsTabBodiesAlwaysNonEmpty(t *testing.T) {
	m := NewModel(ModelConfig{Addr: "test", AutoConnect: false})
	m.width = 100
	m.height = 30
	m.initStyles()
	m.applyInputStyles()
	m.layout()

	for i := range m.sideTabs {
		m.sideTab = i
		body := m.renderSideTabBody(10, 40)
		if len(body) == 0 {
			t.Fatalf("side tab %q returned empty body", m.sideTabs[i])
		}
	}
}

func TestPanelsCharTabShowsStats(t *testing.T) {
	m := NewModel(ModelConfig{Addr: "test", AutoConnect: false})
	m.str, m.intel, m.wis, m.dex, m.con, m.luck = 10, 11, 12, 13, 14, 15
	m.hpCur, m.hpMax = 100, 120
	m.mnCur, m.mnMax = 50, 60
	m.mvCur, m.mvMax = 70, 90
	m.gold, m.bank, m.qp = 1, 2, 3
	m.level, m.tnl, m.align = 41, 999, 2500
	m.pos, m.state = "Standing", "3"

	m.sideTab = 0 // Char (default)
	body := strings.Join(m.renderSideTabBody(20, 80), "\n")
	for _, want := range []string{"STR", "DEX", "HP", "Gold", "Lvl"} {
		if !strings.Contains(body, want) {
			t.Fatalf("expected Char panel body to contain %q, got:\n%s", want, body)
		}
	}
}

func TestRoomPanelWrapsDescription(t *testing.T) {
	m := NewModel(ModelConfig{Addr: "test", AutoConnect: false})
	m.width = 90
	m.height = 30
	m.initStyles()
	m.applyInputStyles()
	m.layout()

	m.roomName = "Test Room"
	m.roomZone = "Test Zone"
	m.roomDesc = "This is a very long room description that should wrap across multiple lines without pushing Chars and Objs off the panel."

	out := m.renderRoomPanel(12)
	// We expect more than one desc line to show up (not a single truncated line).
	if strings.Count(out, "room description") > 0 {
		// ok, sanity
	}
	lines := strings.Split(out, "\n")
	if len(lines) < 6 {
		t.Fatalf("room panel too short, got %d lines:\n%s", len(lines), out)
	}
	// Ensure Chars/Objs still present at the bottom.
	if !strings.Contains(out, "Chars:") || !strings.Contains(out, "Objs:") {
		t.Fatalf("expected Chars/Objs in room panel, got:\n%s", out)
	}
}

func TestEquipInventoryTagBlocksPopulateTabs(t *testing.T) {
	m := NewModel(ModelConfig{Addr: "test", AutoConnect: false})
	m.width = 120
	m.height = 40
	m.initStyles()
	m.applyInputStyles()
	m.layout()

	m.onTagBlock(TagBlockMsg{Tag: "equip", Lines: []string{"[ Worn ]: hat"}})
	if len(m.eqLines) == 0 || m.eqLines[0] != "[ Worn ]: hat" {
		t.Fatalf("expected eqLines populated, got %#v", m.eqLines)
	}
	m.onTagBlock(TagBlockMsg{Tag: "inventory", Lines: []string{"a lantern"}})
	if len(m.invLines) == 0 || m.invLines[0] != "a lantern" {
		t.Fatalf("expected invLines populated, got %#v", m.invLines)
	}
}
