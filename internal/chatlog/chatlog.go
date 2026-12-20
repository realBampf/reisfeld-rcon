// Package chatlog decodes the existing RCON admin-log chat format for monitors.
package chatlog

import (
	"encoding/json"
	"regexp"
	"strings"
)

type Event struct{ Timestamp, Channel, Player, Team, PlayerID, Message string }

var chatPattern = regexp.MustCompile(`CHAT\[([^\]]+)\]\[(.+)\]:\s*(.*)$`)
var timestampPattern = regexp.MustCompile(`\((\d{9,})\)\]\s*CHAT\[`)

func Parse(line string) (Event, bool) {
	m := chatPattern.FindStringSubmatch(line)
	stamp := timestampPattern.FindStringSubmatch(line)
	if len(m) != 4 || len(stamp) != 2 {
		return Event{}, false
	}
	subject := strings.TrimSpace(m[2])
	open := strings.LastIndex(subject, "(")
	close := strings.LastIndex(subject, ")")
	if open < 0 || close <= open {
		return Event{}, false
	}
	identity := subject[open+1 : close]
	slash := strings.LastIndex(identity, "/")
	if slash < 0 {
		return Event{}, false
	}
	id := strings.TrimSpace(identity[slash+1:])
	if id == "" {
		return Event{}, false
	}
	return Event{stamp[1], strings.TrimSpace(m[1]), strings.TrimSpace(subject[:open]), strings.TrimSpace(identity[:slash]), id, strings.TrimSpace(m[3])}, true
}
func (e Event) Key() string {
	return e.Timestamp + "|" + e.PlayerID + "|" + e.Channel + "|" + e.Message
}
func Lines(raw string) []string {
	var wrapped struct {
		Entries []struct {
			Message string `json:"message"`
		} `json:"entries"`
	}
	if json.Unmarshal([]byte(raw), &wrapped) == nil && wrapped.Entries != nil {
		out := []string{}
		for _, e := range wrapped.Entries {
			out = append(out, e.Message)
		}
		return out
	}
	var array []struct {
		Message string `json:"message"`
	}
	if json.Unmarshal([]byte(raw), &array) == nil && array != nil {
		out := []string{}
		for _, e := range array {
			out = append(out, e.Message)
		}
		return out
	}
	return strings.Split(raw, "\n")
}
