package main

import (
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Minimal Bubble Tea app to validate rendering in this environment.
// Quits on q/esc/ctrl+c.

type tickMsg time.Time

type model struct {
	start time.Time
	n     int
}

func (m model) Init() tea.Cmd {
	// Write an out-of-band breadcrumb so we can confirm the program started even
	// if the TUI doesn't render.
	_ = os.WriteFile("/tmp/bt_hello.started", []byte(time.Now().Format(time.RFC3339Nano)+"\n"), 0o644)
	return tea.Tick(150*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tickMsg:
		m.n++
		// Keep ticking so we can see updates on screen.
		return m, tea.Tick(150*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			_ = os.WriteFile("/tmp/bt_hello.quit", []byte(time.Now().Format(time.RFC3339Nano)+"\n"), 0o644)
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() string {
	elapsed := time.Since(m.start).Truncate(10 * time.Millisecond)
	return fmt.Sprintf("Bubble Tea hello world\n\nupdates: %d\nelapsed: %s\n\npress q to quit\n", m.n, elapsed)
}

func main() {
	m := model{start: time.Now()}

	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "run error:", err)
		os.Exit(1)
	}
}

