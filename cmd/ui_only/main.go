package main

import (
	"os"
	"time"

	"github.com/JosiahRoss/aardwolf-go-client/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

// Runs only the TUI model without networking. Useful to isolate rendering bugs.
func main() {
	// No autoconnect: this binary is only for rendering tests.
	m := tui.NewModel(tui.ModelConfig{Addr: "ui-only", AutoConnect: false})
	p := tea.NewProgram(m)
	m.AttachProgram(p)

	// Send a few lines so viewport has content.
	go func() {
		time.Sleep(150 * time.Millisecond)
		p.Send(tui.LineMsg{Line: "ui-only: if you can read this, rendering works"})
		time.Sleep(150 * time.Millisecond)
		p.Send(tui.LineMsg{Line: "press ctrl+c to quit"})
	}()

	if _, err := p.Run(); err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
