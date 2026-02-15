package app

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/JosiahRoss/aardwolf-go-client/internal/store"
	"github.com/JosiahRoss/aardwolf-go-client/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/muesli/termenv"
)

type Config struct {
	Host        string
	Port        int
	DBPath      string
	NoDB        bool
	NoAltScreen bool
	DebugLog    string
	ConLog      string
	ReplayCon   string
	ExportState string
	Prune       bool
	KeepLines   int
	KeepGMCP    int
	KeepTags    int
	KeepEvents  int
	KeepQuests  int
	KeepGroup   int

	Plain bool

	Headless         bool
	HeadlessDuration time.Duration
	ExpectAnyData    bool
	HeadlessVerbose  bool
	Username         string
	Password         string
}

func Run(cfg Config) error {
	addr := net.JoinHostPort(cfg.Host, fmt.Sprintf("%d", cfg.Port))

	// Offline mode: export DB/state to JSON.
	if cfg.ExportState != "" {
		if cfg.NoDB {
			return fmt.Errorf("export-state requires DB enabled")
		}
		st, err := store.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		defer st.Close()
		return ExportStateJSON(cfg.ExportState, st)
	}

	// Offline mode: ingest a log file to update the DB/state.
	if cfg.ReplayCon != "" {
		var st *store.Store
		if !cfg.NoDB {
			var err error
			st, err = store.Open(cfg.DBPath)
			if err != nil {
				return err
			}
			defer st.Close()
		}
		return RunReplay(cfg.ReplayCon, st)
	}

	if cfg.Plain {
		return RunPlain(addr, cfg)
	}
	if cfg.Headless {
		return RunHeadless(addr, cfg)
	}

	var conLog *os.File
	if cfg.ConLog != "" {
		f, err := os.OpenFile(cfg.ConLog, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			return err
		}
		conLog = f
		defer conLog.Close()
	}

	var logFile *os.File
	if cfg.DebugLog != "" {
		f, err := tea.LogToFile(cfg.DebugLog, "debug")
		if err != nil {
			return err
		}
		logFile = f
		defer logFile.Close()
		log.SetOutput(f)
		log.Printf("starting TUI addr=%s noAlt=%v noDB=%v", addr, cfg.NoAltScreen, cfg.NoDB)
	}

	// termenv (used by lipgloss) may try to query terminal status (OSC/DSR) to
	// detect colors/background. Some SSH/PTY setups don't support those queries
	// and the UI appears to "hang" with a blank screen. Force a fixed profile and
	// disable TTY queries.
	// Use the env-based profile (often TrueColor on modern terminals) but don't
	// do active TTY queries.
	termenv.SetDefaultOutput(termenv.NewOutput(os.Stdout, termenv.WithProfile(termenv.EnvColorProfile()), termenv.WithTTY(false)))

	var st *store.Store
	if !cfg.NoDB {
		var err error
		st, err = store.Open(cfg.DBPath)
		if err != nil {
			return err
		}
		if cfg.Prune {
			st.Prune(store.PruneConfig{
				KeepLines:  cfg.KeepLines,
				KeepGMCP:   cfg.KeepGMCP,
				KeepTags:   cfg.KeepTags,
				KeepEvents: cfg.KeepEvents,
				KeepQuests: cfg.KeepQuests,
				KeepGroup:  cfg.KeepGroup,
			})
		}
		defer st.Close()
	}

	m := tui.NewModel(tui.ModelConfig{
		Addr:        addr,
		Store:       st,
		AutoConnect: true,
		ConLog:      conLog,
	})

	opts := []tea.ProgramOption{
		tea.WithContext(context.Background()),
		// Capture mouse wheel so scrolling affects our viewport instead of the
		// terminal's native scrollback.
		tea.WithMouseCellMotion(),
	}
	if !cfg.NoAltScreen {
		opts = append(opts, tea.WithAltScreen())
	}

	p := tea.NewProgram(m, opts...)
	m.AttachProgram(p)

	_, err := p.Run()
	return err
}
