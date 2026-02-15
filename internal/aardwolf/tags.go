package aardwolf

import "strings"

// ParseTagLine parses Aardwolf-style tagged lines like:
//   {stats}a,b,c
//   {roomchars}... or {/roomchars}
//
// Returns (tag, payload, ok).
func ParseTagLine(line string) (string, string, bool) {
	line = strings.TrimSpace(line)
	if len(line) < 3 || line[0] != '{' {
		return "", "", false
	}
	end := strings.IndexByte(line, '}')
	if end <= 1 {
		return "", "", false
	}
	tag := strings.TrimSpace(line[1:end])
	if tag == "" {
		return "", "", false
	}
	payload := strings.TrimSpace(line[end+1:])
	return strings.ToLower(tag), payload, true
}

