package app

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/JosiahRoss/aardwolf-go-client/internal/aardwolf"
	"github.com/JosiahRoss/aardwolf-go-client/internal/store"
)

// RunReplay ingests a con.log-like file (plain lines) and updates the DB/state
// without connecting to the MUD.
func RunReplay(path string, st *store.Store) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	in := bufio.NewScanner(f)
	// Allow long lines (e.g. ASCII art login banners).
	in.Buffer(make([]byte, 64*1024), 2*1024*1024)

	var n int
	var ts aardwolf.TagStream
	for in.Scan() {
		line := strings.TrimRight(in.Text(), "\r\n")
		n++
		if st != nil {
			st.LogLine("in", line)
		}

		if lineEv, blockEv, _ := ts.Feed(line); st != nil {
			if lineEv != nil {
				st.LogTag(lineEv.Tag, lineEv.Payload, lineEv.RawLine)
				st.SetState("tag", lineEv.Tag, lineEv.Payload)
				if lineEv.Tag == "stats" {
					fields := aardwolf.ParseStatsPayload(lineEv.Payload)
					st.SetState("tag.stats", "raw", lineEv.Payload)
					st.SetState("tag.stats", "fields", aardwolf.StatsFieldsJSON(fields))
				}
			}
			if blockEv != nil {
				payload := strings.Join(blockEv.Lines, "\n")
				st.LogTag(blockEv.Tag, payload, blockEv.Raw)
				st.SetState("tagblock", blockEv.Tag, payload)
			}
		}
	}
	if err := in.Err(); err != nil {
		return err
	}
	if st != nil {
		st.LogEvent("system", fmt.Sprintf("replay ingested %d lines from %s", n, path))
	}
	return nil
}
