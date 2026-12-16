package sample

import (
	"encoding/binary"
	"hash/fnv"
)

const (
	// DefaultSize is a uniform question sample. Twenty thousand labels are
	// about four times the first GPU run. Answers are not included.
	DefaultSize = 20000
	// MinRunes drops posts that are too short to label.
	MinRunes = 40
	// DefaultBodyRunes caps the title and body sent to the model.
	DefaultBodyRunes = 1500
)

// Item is one sampled question. Tag is the first tag the question already had.
// Year and Accepted come from the row, not from the model.
type Item struct {
	ID       int64
	Tag      string
	Text     string
	Year     int32
	Accepted bool
}

// Snap is the sample cursor. Through is a row-boundary offset.
// Size is the target the cursor was built for. Published is true after the
// items have been handed to the queue.
type Snap struct {
	Through   int64
	Size      int
	Published bool
	Items     []Item
}

// Score is the order used to pick the sample. Lower scores are kept.
func Score(id int64) uint64 {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(id))
	h := fnv.New64a()
	_, _ = h.Write(buf[:])
	return h.Sum64()
}

// EnoughText reports whether the plain text is worth a model call.
func EnoughText(text string) bool {
	n := 0
	for range text {
		n++
		if n >= MinRunes {
			return true
		}
	}
	return false
}

// Set holds the K lowest-scoring question ids. Replay keeps the same set.
type Set struct {
	K        int
	items    []Item
	worstAt  int
	worstID  int64
	hasWorst bool
}

func New(k int) *Set {
	if k < 0 {
		k = 0
	}
	return &Set{K: k, items: make([]Item, 0, k)}
}

func (s *Set) Len() int { return len(s.items) }

func (s *Set) Items() []Item {
	return append([]Item(nil), s.items...)
}

func (s *Set) Restore(items []Item) {
	s.items = append([]Item(nil), items...)
	if s.K >= 0 && len(s.items) > s.K {
		best := make([]Item, 0, s.K)
		for _, item := range s.items {
			best = keepBest(best, s.K, item)
		}
		s.items = best
	}
	s.reindex()
}

// WouldAdmit reports whether this id might enter the set.
// The caller uses it to avoid copying a body that cannot be selected.
func (s *Set) WouldAdmit(id int64) bool {
	if s == nil || s.K <= 0 || id <= 0 {
		return false
	}
	if len(s.items) < s.K {
		return true
	}
	if !s.hasWorst {
		return true
	}
	return !better(s.worstID, id)
}

// Admit inserts the item when its id is among the K lowest scores.
func (s *Set) Admit(item Item) bool {
	if s == nil || s.K <= 0 || item.ID <= 0 {
		return false
	}
	for _, cur := range s.items {
		if cur.ID == item.ID {
			return false
		}
	}
	if len(s.items) < s.K {
		s.items = append(s.items, item)
		s.reindex()
		return true
	}
	if !s.WouldAdmit(item.ID) {
		return false
	}
	s.items[s.worstAt] = item
	s.reindex()
	return true
}

func (s *Set) reindex() {
	s.hasWorst = len(s.items) >= s.K && s.K > 0 && len(s.items) > 0
	if !s.hasWorst {
		s.worstAt = 0
		s.worstID = 0
		return
	}
	s.worstAt = 0
	s.worstID = s.items[0].ID
	for i, item := range s.items[1:] {
		if better(s.worstID, item.ID) {
			s.worstAt = i + 1
			s.worstID = item.ID
		}
	}
}

func keepBest(items []Item, k int, item Item) []Item {
	if len(items) < k {
		return append(items, item)
	}
	worst := 0
	for i := 1; i < len(items); i++ {
		if better(items[worst].ID, items[i].ID) {
			worst = i
		}
	}
	if better(items[worst].ID, item.ID) {
		items[worst] = item
	}
	return items
}

// better reports whether a should be kept instead of b.
func better(a, b int64) bool {
	as, bs := Score(a), Score(b)
	if as != bs {
		return as < bs
	}
	return a < b
}
