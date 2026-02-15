package aardwolf

import (
	"encoding/json"
	"strings"
)

// ParseStatsPayload splits a {stats} payload into fields.
// We intentionally don't assume a specific schema yet; Aardwolf tag formats
// can vary. We'll store raw + fields and decide on meaning later.
func ParseStatsPayload(payload string) []string {
	if strings.TrimSpace(payload) == "" {
		return nil
	}
	parts := strings.Split(payload, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func StatsFieldsJSON(fields []string) string {
	b, err := json.Marshal(fields)
	if err != nil {
		return ""
	}
	return string(b)
}

