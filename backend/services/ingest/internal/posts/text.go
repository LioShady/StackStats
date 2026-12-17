package posts

import (
	"html"
	"strings"
)

// PlainText turns an XML-escaped HTML attribute into plain text.
func PlainText(escaped string, maxRunes int) string {
	plain := strings.Join(strings.Fields(stripTags(html.UnescapeString(escaped))), " ")
	return capRunes(plain, maxRunes)
}

// Clip joins a title and body and limits the result to maxRunes.
func Clip(title, body string, maxRunes int) string {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	switch {
	case title == "" && body == "":
		return ""
	case title == "":
		return capRunes(body, maxRunes)
	case body == "":
		return capRunes(title, maxRunes)
	default:
		return capRunes(title+"\n"+body, maxRunes)
	}
}

func stripTags(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '<' {
			b.WriteByte(s[i])
			i++
			continue
		}
		end := strings.IndexByte(s[i:], '>')
		if end < 0 {
			b.WriteString(s[i:])
			break
		}
		b.WriteByte(' ')
		i += end + 1
	}
	return b.String()
}

func capRunes(s string, n int) string {
	if n <= 0 || s == "" {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return strings.TrimSpace(s[:i])
		}
		count++
	}
	return s
}
