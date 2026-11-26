package proto

import (
	"strconv"
	"strings"
)

const marker = "FB1|"

// Msg is one addon line from the chat log or SavedVariables.
type Msg struct {
	Op       string
	ID       string
	Version  string
	Name     string
	Class    string
	Level    int
	Zone     string
	TS       int64
	Slot     int
	Item     int
	Quality  int
	Ilvl     int
	Enchant  int
	ItemName string
}

// Extract pulls an FB1 payload out of a chat-log or SavedVariables line.
// Chat lines use "^" because SendChatMessage rejects "|".
func Extract(line string) (Msg, bool) {
	if !strings.Contains(line, marker) {
		if i := strings.Index(line, "FB1^"); i >= 0 {
			line = line[:i] + strings.ReplaceAll(line[i:], "^", "|")
		}
	}
	i := strings.Index(line, marker)
	if i < 0 {
		return Msg{}, false
	}
	body := strings.TrimSpace(line[i+len(marker):])
	op, rest, ok := strings.Cut(body, "|")
	if !ok || op == "" {
		return Msg{}, false
	}
	switch op {
	case "H":
		f := splitRest(rest, 5)
		level, _ := strconv.Atoi(f[3])
		return Msg{Op: op, Version: f[0], Name: f[1], Class: f[2], Level: level, Zone: f[4]}, true
	case "L", "T":
		f := splitRest(rest, 6)
		ts, _ := strconv.ParseInt(f[1], 10, 64)
		level, _ := strconv.Atoi(f[4])
		return Msg{Op: op, ID: f[0], TS: ts, Name: f[2], Class: f[3], Level: level, Zone: f[5]}, true
	case "C":
		f := splitRest(rest, 2)
		return Msg{Op: op, ID: f[0], Name: f[1]}, true
	case "S":
		f := splitRest(rest, 8)
		slot, _ := strconv.Atoi(f[2])
		item, _ := strconv.Atoi(f[3])
		quality, _ := strconv.Atoi(f[4])
		ilvl, _ := strconv.Atoi(f[5])
		enchant, _ := strconv.Atoi(f[6])
		return Msg{
			Op: op, ID: f[0], Name: f[1],
			Slot: slot, Item: item, Quality: quality, Ilvl: ilvl, Enchant: enchant,
			ItemName: f[7],
		}, true
	case "U":
		version, id, _ := strings.Cut(rest, "|")
		return Msg{Op: op, Version: version, ID: id}, true
	default:
		return Msg{}, false
	}
}

// splitRest splits s into n fields. The last field keeps any remaining pipes.
func splitRest(s string, n int) []string {
	out := make([]string, 0, n)
	for len(out) < n-1 {
		i := strings.IndexByte(s, '|')
		if i < 0 {
			out = append(out, s)
			s = ""
			break
		}
		out = append(out, s[:i])
		s = s[i+1:]
	}
	if len(out) < n {
		out = append(out, s)
	}
	for len(out) < n {
		out = append(out, "")
	}
	return out
}
