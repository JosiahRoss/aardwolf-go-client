package gmcp

import (
	"encoding/json"
	"strings"
)

// Message is a single GMCP payload: "<module> <json-or-text>".
type Message struct {
	Module string
	Raw    string
	JSON   any // nil if not JSON
}

func Parse(payload []byte) Message {
	s := strings.TrimSpace(string(payload))
	if s == "" {
		return Message{}
	}

	mod := s
	rest := ""
	if idx := strings.IndexByte(s, ' '); idx >= 0 {
		mod = strings.TrimSpace(s[:idx])
		rest = strings.TrimSpace(s[idx+1:])
	}
	mod = strings.ToLower(mod)

	var js any
	if rest != "" && (strings.HasPrefix(rest, "{") || strings.HasPrefix(rest, "[")) {
		_ = json.Unmarshal([]byte(rest), &js) // best-effort
	}

	return Message{
		Module: mod,
		Raw:    rest,
		JSON:   js,
	}
}
