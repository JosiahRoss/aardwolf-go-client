package tea

import (
	"github.com/charmbracelet/lipgloss"
)

func init() {
	// Patched in this repo: do not query the terminal for background/foreground
	// colors at init-time. That query uses OSC/DSR and can fail or hang on some
	// SSH/PTY setups (manifesting as a blank screen). We'll pick a sane default
	// and let applications override if they want.
	lipgloss.SetHasDarkBackground(true)
}
