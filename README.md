# aardwolf-go-client

Terminal MUD client (SSH-friendly) with first-class GMCP support, structured logging, and a responsive TUI.

## Goals

- Fast, responsive terminal UI (scrollback, input, panes)
- Correct telnet negotiation + GMCP parsing
- Durable, queryable history (SQLite)
- Scripting hooks (later)

## Layout

- `cmd/aardwolf/`: main entrypoint
- `internal/telnet/`: telnet protocol + stream decoder
- `internal/gmcp/`: GMCP parser + typed events
- `internal/tui/`: Bubble Tea UI
- `internal/store/`: SQLite storage
- `internal/app/`: glue (event bus, state, wiring)

## Status

Active development. Core telnet + GMCP + tag parsing is working, with a multi-pane Bubble Tea TUI, SQLite logging, and basic EQ/Inv/Quest panels.

## Running

Build:

```bash
cd /home/jrs/Documents/aardwolf-go-client
/home/jrs/.local/go/bin/go build -o aardwolf ./cmd/aardwolf
```

Run (TUI):

```bash
./aardwolf
```

Run (plain stdin/stdout, no TUI):

```bash
./aardwolf -plain
```

Run (headless smoke test):

```bash
./aardwolf -headless -headless-duration 6s
```

Debug log (safe with TUI; writes to file):

```bash
./aardwolf -debug-log /tmp/aardwolf.debug.log
```

By default we append incoming output to `con.log` (can be disabled with `-con-log ""`).

## Debugging And Performance Notes

- Never print to stdout/stderr while Bubble Tea is running.
  - Stray `fmt.Println`, `log.Printf`, or a panic can corrupt the TUI render and looks like duplicated rows/lines.
  - Use `-debug-log /tmp/aardwolf.debug.log` or emit messages into the TUI log stream instead.
- Network pipeline (where output comes from):
  - `internal/tui/model.go:readLoop()` reads TCP, feeds `internal/telnet` parser, then emits:
    - `LineMsg` for normal display lines
    - `GMCPMsg` for GMCP subnegotiation payloads
    - `TagMsg` / `TagBlockMsg` for Aardwolf `{tag}` and `{tag}...{/tag}` output
  - Read loop uses a short read deadline (prompt-flush) to make prompts visible even without a trailing newline.
- Duplicate lines:
  - There is a small dedupe in `internal/tui/model.go` that drops exact repeats within ~150ms.
  - If you still see duplicates, compare behavior in `-plain` mode and check `con.log` for actual duplicate bytes vs. render corruption.
- Map capture:
  - Map candidate capture is disabled until we detect "in-game" state (GMCP `char.*`/`room.*`/`group*`/`comm.quest` or `{stats}`/`{roomchars}`/`{map}` blocks).
  - This avoids treating pre-login splash/banner ASCII as map.
- SQLite overhead:
  - DB logging is per line/GMCP/tag when enabled.
  - To isolate DB impact: try `-no-db`.
