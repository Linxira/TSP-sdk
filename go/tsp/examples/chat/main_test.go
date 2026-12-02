package main

import (
	"testing"

	"github.com/Linxira-OS/TSP-sdk/go/tsp"
)

func TestDraftEditsCodePoints(t *testing.T) {
	c := new(chat)
	c.insert("A😀界e\u0301")
	c.key(tsp.Key{Name: "home"})
	c.key(tsp.Key{Name: "right"})
	c.key(tsp.Key{Name: "delete"})
	if string(c.draft) != "A界e\u0301" {
		t.Fatal(string(c.draft))
	}
	c.key(tsp.Key{Name: "right"})
	c.key(tsp.Key{Name: "backspace"})
	c.insert("🙂")
	if string(c.draft) != "A🙂e\u0301" || c.cursor != 2 {
		t.Fatal(string(c.draft), c.cursor)
	}
}
