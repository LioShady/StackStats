package sample

import (
	"reflect"
	"slices"
	"testing"
)

func TestBottomKIsOrderIndependent(t *testing.T) {
	forward := New(5)
	backward := New(5)
	ids := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 20, 40, 80}
	for _, id := range ids {
		forward.Admit(Item{ID: id, Tag: "go", Text: "text"})
	}
	slices.Reverse(ids)
	for _, id := range ids {
		backward.Admit(Item{ID: id, Tag: "go", Text: "text"})
	}
	if !sameIDs(forward.Items(), backward.Items()) {
		t.Fatalf("forward %v backward %v", idsOf(forward), idsOf(backward))
	}
	if forward.Len() != 5 {
		t.Fatalf("size %d", forward.Len())
	}
	again := New(5)
	again.Restore(forward.Items())
	for _, id := range ids {
		if again.Admit(Item{ID: id, Tag: "go", Text: "text"}) {
			t.Fatalf("replay admitted %d", id)
		}
	}
	if !sameIDs(forward.Items(), again.Items()) {
		t.Fatalf("replay changed the set")
	}
}

func TestWouldAdmitSkipsLosersOnceFull(t *testing.T) {
	set := New(1)
	var winner int64
	for id := int64(1); id <= 30; id++ {
		set.Admit(Item{ID: id, Tag: "go", Text: "text"})
		winner = set.Items()[0].ID
	}
	for id := int64(31); id <= 80; id++ {
		if better(winner, id) && set.WouldAdmit(id) {
			t.Fatalf("id %d should not be captured ahead of %d", id, winner)
		}
		if better(id, winner) && !set.WouldAdmit(id) {
			t.Fatalf("id %d should replace %d", id, winner)
		}
	}
}

func TestEnoughText(t *testing.T) {
	if EnoughText("short") {
		t.Fatal("short text was accepted")
	}
	if !EnoughText("How do I reverse a linked list without extra memory?") {
		t.Fatal("question text was rejected")
	}
}

func idsOf(set *Set) []int64 {
	return itemIDs(set.Items())
}

func itemIDs(items []Item) []int64 {
	out := make([]int64, len(items))
	for i, item := range items {
		out[i] = item.ID
	}
	slices.Sort(out)
	return out
}

func sameIDs(a, b []Item) bool {
	return reflect.DeepEqual(itemIDs(a), itemIDs(b))
}
