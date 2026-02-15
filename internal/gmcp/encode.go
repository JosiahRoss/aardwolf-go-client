package gmcp

import (
	"encoding/json"
	"fmt"
)

// Encode builds a GMCP payload (not including the telnet IAC SB/SE framing).
// The wire payload is "<module> <data>" or just "<module>" if data is empty.
func Encode(module string, data string) []byte {
	if data == "" {
		return []byte(module)
	}
	return []byte(fmt.Sprintf("%s %s", module, data))
}

func EncodeJSON(module string, v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		// Best-effort: fallback to empty data.
		return Encode(module, "")
	}
	return Encode(module, string(b))
}

