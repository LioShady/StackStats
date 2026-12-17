package topic

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const maxRunes = 40

// Normalize keeps the first line of a model reply as a short topic.
func Normalize(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	s = strings.Trim(s, "\"'` .")
	s = strings.Join(strings.Fields(strings.ToLower(s)), " ")
	n := 0
	for i := range s {
		if n == maxRunes {
			return strings.TrimSpace(s[:i])
		}
		n++
	}
	return s
}

var intents = map[string]struct{}{
	"bug": {}, "how-to": {}, "comparison": {}, "concept": {}, "design": {},
}

var tones = map[string]struct{}{
	"neutral": {}, "frustrated": {}, "confused": {}, "urgent": {},
}

// Fields is the label for one question. Topic is free text. The other
// fields belong to closed sets so the sample can be counted.
type Fields struct {
	Topic    string
	Intent   string
	Tone     string
	HasError bool
}

// Parse reads the model JSON. Year and the accepted flag are not asked of the model.
func Parse(raw string) (Fields, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSpace(strings.TrimSuffix(raw, "```"))
	start := strings.IndexByte(raw, '{')
	end := strings.LastIndexByte(raw, '}')
	if start < 0 || end <= start {
		return Fields{}, fmt.Errorf("label is not json")
	}
	var body struct {
		Topic    string `json:"topic"`
		Intent   string `json:"intent"`
		Tone     string `json:"tone"`
		HasError bool   `json:"has_error"`
	}
	slice := raw[start : end+1]
	if err := json.Unmarshal([]byte(slice), &body); err != nil {
		if err := json.Unmarshal([]byte(repairJSON(slice)), &body); err != nil {
			return Fields{}, err
		}
	}
	fields := Fields{
		Topic:    Normalize(body.Topic),
		Intent:   strings.ToLower(strings.TrimSpace(body.Intent)),
		Tone:     strings.ToLower(strings.TrimSpace(body.Tone)),
		HasError: body.HasError,
	}
	if fields.Topic == "" {
		return Fields{}, fmt.Errorf("empty topic")
	}
	if _, ok := intents[fields.Intent]; !ok {
		return Fields{}, fmt.Errorf("intent %q", fields.Intent)
	}
	if _, ok := tones[fields.Tone]; !ok {
		return Fields{}, fmt.Errorf("tone %q", fields.Tone)
	}
	return fields, nil
}

var (
	trailingComma = regexp.MustCompile(`,\s*([}\]])`)
	bareKey       = regexp.MustCompile(`([{,]\s*)([A-Za-z_][A-Za-z0-9_]*)(\s*:)`)
)

// repairJSON accepts the loose objects a small model emits: escaped quotes,
// unquoted keys, and a comma before the closing brace.
func repairJSON(raw string) string {
	raw = strings.ReplaceAll(raw, `\"`, `"`)
	raw = trailingComma.ReplaceAllString(raw, "$1")
	return bareKey.ReplaceAllString(raw, `${1}"${2}"${3}`)
}

// Disposition acks a successful label. A failed delivery is retried once,
// then discarded so one post cannot block the queue.
func Disposition(err error, redelivered bool) (ack bool, requeue bool) {
	if err == nil {
		return true, false
	}
	if redelivered {
		return false, false
	}
	return false, true
}
