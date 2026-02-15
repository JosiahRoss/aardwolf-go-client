package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/JosiahRoss/aardwolf-go-client/internal/app"
)

func main() {
	var cfg app.Config
	flag.StringVar(&cfg.Host, "host", "aardwolf.org", "MUD host")
	flag.IntVar(&cfg.Port, "port", 4000, "MUD port")
	flag.StringVar(&cfg.DBPath, "db", "aardwolf.sqlite", "SQLite database path (relative to cwd)")
	flag.BoolVar(&cfg.NoDB, "no-db", false, "Disable SQLite logging")
	flag.BoolVar(&cfg.NoAltScreen, "no-alt", false, "Disable alternate screen mode")
	flag.BoolVar(&cfg.Plain, "plain", false, "Run a plain stdin/stdout client (no TUI), useful over restricted SSH terminals")
	flag.BoolVar(&cfg.Headless, "headless", false, "Run a non-interactive connect/parse smoke test and exit")
	flag.DurationVar(&cfg.HeadlessDuration, "headless-duration", 6*time.Second, "How long headless mode should run before exiting (or earlier if expectations are met)")
	flag.BoolVar(&cfg.ExpectAnyData, "expect-data", true, "In headless mode: require receiving at least one display byte")
	flag.BoolVar(&cfg.HeadlessVerbose, "headless-verbose", true, "In headless mode: print progress and a short summary")
	flag.StringVar(&cfg.Username, "user", "", "Optional: send this username on connect (headless only; avoid using on shared systems)")
	flag.StringVar(&cfg.Password, "pass", "", "Optional: send this password on connect (headless only; avoid using on shared systems)")
	flag.StringVar(&cfg.DebugLog, "debug-log", "", "Write Bubble Tea debug logs to this file (example: /tmp/aardwolf.debug.log)")
	flag.StringVar(&cfg.ConLog, "con-log", "con.log", "Append incoming output to this file (set empty to disable)")
	flag.StringVar(&cfg.ReplayCon, "replay-con", "", "Offline: ingest a con.log-like file into the DB/state (no network)")
	flag.StringVar(&cfg.ExportState, "export-state", "", "Offline: export latest DB state to JSON at this path (no network)")
	flag.BoolVar(&cfg.Prune, "prune", true, "Prune DB tables on startup to keep size bounded (DB must be enabled)")
	flag.IntVar(&cfg.KeepLines, "keep-lines", 200000, "If pruning: keep last N lines")
	flag.IntVar(&cfg.KeepGMCP, "keep-gmcp", 200000, "If pruning: keep last N GMCP rows")
	flag.IntVar(&cfg.KeepTags, "keep-tags", 50000, "If pruning: keep last N tag rows")
	flag.IntVar(&cfg.KeepEvents, "keep-events", 20000, "If pruning: keep last N event rows")
	flag.IntVar(&cfg.KeepQuests, "keep-quests", 50000, "If pruning: keep last N quest rows")
	flag.IntVar(&cfg.KeepGroup, "keep-group", 50000, "If pruning: keep last N group-member rows")
	flag.Parse()

	if err := app.Run(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
