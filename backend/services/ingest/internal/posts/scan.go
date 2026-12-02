package posts

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"strconv"
	"strings"
)

const maxRowBytes = 32 << 20

// Row is one Posts.xml <row> element.
// Title and Text are plain text, and only when CaptureText accepts the row.
type Row struct {
	ID          int64
	PostTypeID  int
	Year        int32
	OwnerUserID int64
	Accepted    bool
	Tags        []string
	HasYear     bool
	Title       string
	Text        string
}

// Scanner walks Posts.xml from a byte offset. The offset must fall on a boundary
// between rows (or at the start of the file).
type Scanner struct {
	r     io.Reader
	buf   []byte
	base  int64
	i     int
	eof   bool
	keep  func(*Row) bool
	limit int
}

// CaptureText keeps plain title and body only for rows the predicate accepts.
// The predicate sees every attribute except title and body, so it can decide
// from the post id before those fields are copied.
func (s *Scanner) CaptureText(keep func(*Row) bool, limit int) {
	s.keep = keep
	if limit <= 0 {
		limit = 1500
	}
	s.limit = limit
}

func NewScanner(r io.ReadSeeker, offset int64) (*Scanner, error) {
	if _, err := r.Seek(offset, io.SeekStart); err != nil {
		return nil, err
	}
	return &Scanner{r: r, base: offset, buf: make([]byte, 0, 1<<20)}, nil
}

// Next returns the next row and the file offset immediately after that row.
func (s *Scanner) Next() (Row, int64, error) {
	marker := []byte("<row")
	for {
		rel := bytes.Index(s.buf[s.i:], marker)
		if rel == -1 {
			if s.eof {
				return Row{}, 0, io.EOF
			}
			keep := len(marker) - 1
			if avail := len(s.buf) - s.i; avail > keep {
				s.i = len(s.buf) - keep
			}
			if err := s.fill(); err != nil {
				return Row{}, 0, err
			}
			continue
		}
		s.i += rel
		for {
			endRel := bytes.IndexByte(s.buf[s.i:], '>')
			if endRel >= 0 {
				tag := s.buf[s.i : s.i+endRel+1]
				row, err := parseRowTag(tag, s.keep, s.limit)
				if err != nil {
					return Row{}, 0, fmt.Errorf("row at %d: %w", s.base+int64(s.i), err)
				}
				endOff := s.base + int64(s.i+endRel+1)
				s.i += endRel + 1
				if s.i > 1<<20 {
					s.compact()
				}
				return row, endOff, nil
			}
			if s.eof {
				return Row{}, 0, fmt.Errorf("unterminated row at %d", s.base+int64(s.i))
			}
			if len(s.buf)-s.i > maxRowBytes {
				return Row{}, 0, fmt.Errorf("row exceeds %d bytes at %d", maxRowBytes, s.base+int64(s.i))
			}
			s.compact()
			if err := s.fill(); err != nil {
				return Row{}, 0, err
			}
		}
	}
}

func (s *Scanner) fill() error {
	if cap(s.buf)-len(s.buf) < 64<<10 {
		next := make([]byte, len(s.buf), len(s.buf)+(1<<20))
		copy(next, s.buf)
		s.buf = next
	}
	n, err := s.r.Read(s.buf[len(s.buf):cap(s.buf)])
	s.buf = s.buf[:len(s.buf)+n]
	if err == io.EOF {
		s.eof = true
		return nil
	}
	if err != nil {
		return err
	}
	if n == 0 {
		s.eof = true
	}
	return nil
}

func (s *Scanner) compact() {
	if s.i == 0 {
		return
	}
	remain := copy(s.buf, s.buf[s.i:])
	s.buf = s.buf[:remain]
	s.base += int64(s.i)
	s.i = 0
}

func parseRowTag(tag []byte, keep func(*Row) bool, limit int) (Row, error) {
	var row Row
	var titleSpan, bodySpan struct {
		start int
		end   int
		ok    bool
	}
	i := 0
	if bytes.HasPrefix(tag, []byte("<row")) {
		i = 4
	}
	for i < len(tag) {
		for i < len(tag) && isSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] == '>' || tag[i] == '/' {
			break
		}
		nameStart := i
		for i < len(tag) && tag[i] != '=' && !isSpace(tag[i]) && tag[i] != '>' {
			i++
		}
		name := string(tag[nameStart:i])
		for i < len(tag) && tag[i] != '=' && tag[i] != '>' {
			i++
		}
		if i >= len(tag) || tag[i] != '=' {
			return Row{}, fmt.Errorf("attribute %s has no value", name)
		}
		i++
		if i >= len(tag) || tag[i] != '"' {
			return Row{}, fmt.Errorf("attribute %s is not quoted", name)
		}
		i++
		valStart := i
		for i < len(tag) && tag[i] != '"' {
			i++
		}
		if i >= len(tag) {
			return Row{}, fmt.Errorf("attribute %s is unterminated", name)
		}
		switch name {
		case "Body":
			bodySpan = struct {
				start int
				end   int
				ok    bool
			}{valStart, i, true}
		case "Title":
			titleSpan = struct {
				start int
				end   int
				ok    bool
			}{valStart, i, true}
		default:
			if err := applyAttr(&row, name, html.UnescapeString(string(tag[valStart:i]))); err != nil {
				return Row{}, err
			}
		}
		i++
	}
	if keep != nil && keep(&row) {
		if titleSpan.ok {
			row.Title = PlainText(string(tag[titleSpan.start:titleSpan.end]), limit)
		}
		if bodySpan.ok {
			row.Text = PlainText(string(tag[bodySpan.start:bodySpan.end]), limit)
		}
	}
	return row, nil
}

func applyAttr(row *Row, name, val string) error {
	switch name {
	case "Id":
		id, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return fmt.Errorf("Id %q: %w", val, err)
		}
		row.ID = id
	case "PostTypeId":
		n, err := strconv.Atoi(val)
		if err != nil {
			return fmt.Errorf("PostTypeId %q: %w", val, err)
		}
		row.PostTypeID = n
	case "CreationDate":
		if len(val) >= 5 && val[4] == '-' {
			year, err := strconv.Atoi(val[:4])
			if err == nil {
				row.Year = int32(year)
				row.HasYear = true
			}
		}
	case "OwnerUserId":
		id, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return fmt.Errorf("OwnerUserId %q: %w", val, err)
		}
		row.OwnerUserID = id
	case "AcceptedAnswerId":
		id, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return fmt.Errorf("AcceptedAnswerId %q: %w", val, err)
		}
		row.Accepted = id > 0
	case "Tags":
		row.Tags = splitTags(val)
	}
	return nil
}

func splitTags(s string) []string {
	s = strings.TrimPrefix(s, "<")
	s = strings.TrimSuffix(s, ">")
	if s == "" {
		return nil
	}
	return strings.Split(s, "><")
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\r' || b == '\t'
}
