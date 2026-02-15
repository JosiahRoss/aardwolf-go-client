package store

import (
	"path/filepath"
	"testing"
)

func TestOpenAndLog(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.sqlite")

	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	st.LogLine("in", "hello")
	st.LogLine("out", "look")
	st.LogGMCP("char.status", "{\"level\":1}")
}
