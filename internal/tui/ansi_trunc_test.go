package tui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestTruncANSIByWidth_PreservesVisibleWidth(t *testing.T) {
	red := "\x1b[31m"
	reset := "\x1b[0m"
	s := red + "HELLO" + reset + " world"

	out := truncANSIByWidth(s, 7) // "HELLO w"
	if lipgloss.Width(out) != 7 {
		t.Fatalf("expected visible width 7, got %d (%q)", lipgloss.Width(out), out)
	}
}
