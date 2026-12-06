package tsp

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// feedItems feeds data in pieces of step bytes (0: one piece) and returns
// every item plus what Flush releases.
func feedItems(data []byte, step int) []Item {
	var p Parser
	var items []Item
	if step <= 0 {
		items = append(items, p.Feed(data)...)
	} else {
		for at := 0; at < len(data); at += step {
			items = append(items, p.Feed(data[at:min(at+step, len(data))])...)
		}
	}
	items = append(items, p.Flush()...)
	return items
}

// summarize reduces parsed items to what the framing fixtures agree on.
func summarize(items []Item) (term string, events []string, keys []byte) {
	for _, it := range items {
		switch {
		case it.Keys != nil:
			keys = append(keys, it.Keys...)
		case it.Reply != nil && it.Reply.Hello != nil:
			term = it.Reply.Hello.Term
		case it.Event != nil:
			events = append(events, it.Event.Type())
		}
	}
	return term, events, keys
}

// TestParserHostFramingFixtures reads recorded APC, OSC 877 and ConPTY host
// streams and checks that every split produces the same reply, chunked
// events and passthrough keys.
func TestParserHostFramingFixtures(t *testing.T) {
	for _, name := range []string{"apc", "osc", "conpty"} {
		data, err := os.ReadFile(filepath.Join("testdata", "host_"+name+".bin"))
		if err != nil {
			t.Fatal(err)
		}
		for _, step := range []int{0, 1, 7, 64} {
			items := feedItems(data, step)
			term, events, keys := summarize(items)
			if term != "zeta" {
				t.Fatalf("%s step %d: hello term %q, items %+v", name, step, term, items)
			}
			if strings.Join(events, ",") != "resize,theme" {
				t.Fatalf("%s step %d: events %v", name, step, events)
			}
			if string(keys) != "preq" {
				t.Fatalf("%s step %d: keys %q", name, step, keys)
			}
			for _, it := range items {
				if it.Event != nil && it.Event.Type() == "resize" {
					r := it.Event.(*Resize)
					if r.Cols != 100 || r.Cell.W != 8 || r.Cell.H != 16 || !r.Visible {
						t.Fatalf("%s step %d: resize %+v", name, step, r)
					}
				}
			}
		}
	}
}

// TestParserChunkedMessage tests reassembling a c=/m=1 reply and event.
func TestParserChunkedMessage(t *testing.T) {
	const reply1 = "\x1b_tsp;r;c=r;m=1;{\"r\":\"hello\",\"v\":1,\x1b\\"
	const reply2 = "\x1b_tsp;r;c=r;\"term\":\"zeta\"}\x1b\\"
	var p Parser
	if items := p.Feed([]byte(reply1)); len(items) != 0 {
		t.Fatalf("partial reply produced %+v", items)
	}
	items := p.Feed([]byte(reply2))
	if len(items) != 1 || items[0].Reply == nil || items[0].Reply.Hello == nil || items[0].Reply.Hello.Term != "zeta" {
		t.Fatalf("reply %+v", items)
	}

	const event1 = "\x1b_tsp;e;c=e;m=1;{\"ev\":\"resize\",\"cols\":100,\x1b\\"
	const event2 = "\x1b_tsp;e;c=e;\"cell\":{\"w\":8,\"h\":16}}\x1b\\"
	items = p.Feed([]byte(event1))
	if len(items) != 0 {
		t.Fatalf("partial event produced %+v", items)
	}
	items = p.Feed([]byte(event2))
	if len(items) != 1 || items[0].Event == nil || items[0].Event.Type() != "resize" {
		t.Fatalf("event %+v", items)
	}
	if r := items[0].Event.(*Resize); r.Cols != 100 || r.Cell.W != 8 {
		t.Fatalf("resize %+v", r)
	}
}

// TestParserChunkBounds checks the message size, part count and pending
// message bounds.
func TestParserChunkBounds(t *testing.T) {
	frame := func(params, body string) string {
		return "\x1b_tsp;e;" + params + body + "\x1b\\"
	}
	t.Run("message bytes", func(t *testing.T) {
		var p Parser
		half := strings.Repeat("x", MaxInputMessage/2+1)
		if items := p.Feed([]byte(frame("c=big;m=1;", half))); len(items) != 0 {
			t.Fatalf("first chunk produced %+v", items)
		}
		if items := p.Feed([]byte(frame("c=big;", half))); len(items) != 0 {
			t.Fatalf("oversized message produced %+v", items)
		}
		if len(p.chunks) != 0 {
			t.Fatalf("oversized chunk kept %d pending", len(p.chunks))
		}
	})
	t.Run("parts", func(t *testing.T) {
		var p Parser
		for i := range MaxChunkParts + 1 {
			if items := p.Feed([]byte(frame("c=parts;m=1;", "x"))); len(items) != 0 {
				t.Fatalf("part %d produced %+v", i, items)
			}
		}
		if len(p.chunks) != 0 {
			t.Fatalf("over-part chunk kept %d pending", len(p.chunks))
		}
	})
	t.Run("pending messages", func(t *testing.T) {
		var p Parser
		for i := range MaxPendingChunks + 1 {
			p.Feed([]byte(frame("c="+string(rune('a'+i))+";m=1;", `{"ev":"theme","dark":`)))
		}
		if len(p.chunks) != MaxPendingChunks {
			t.Fatalf("pending %d, want %d", len(p.chunks), MaxPendingChunks)
		}
		// The next id was kept and completes.
		items := p.Feed([]byte(frame("c=b;", "true}")))
		if len(items) != 1 || items[0].Event == nil || items[0].Event.Type() != "theme" {
			t.Fatalf("kept chunk: %+v", items)
		}
		// The oldest id was evicted; its tail must not complete a message.
		if items := p.Feed([]byte(frame("c=a;", "true}"))); len(items) != 0 {
			t.Fatalf("evicted chunk completed: %+v", items)
		}
	})
	t.Run("marker without id", func(t *testing.T) {
		var p Parser
		if items := p.Feed([]byte(frame("m=1;", `{"ev":"theme","dark":true}`))); len(items) != 0 {
			t.Fatalf("m=1 without c produced %+v", items)
		}
	})
}

// TestParserConPTYBytes checks the exact ESC record the host writes to a
// stock ConPTY input, including a split inside it.
func TestParserConPTYBytes(t *testing.T) {
	message := "\x1b]877;tsp;e;{\"ev\":\"theme\",\"dark\":true}\x1b\\"
	encoded := strings.ReplaceAll(message, "\x1b", conptyEscape)
	for split := range len(encoded) + 1 {
		var p Parser
		items := p.Feed([]byte(encoded[:split]))
		items = append(items, p.Feed([]byte(encoded[split:]))...)
		if len(items) != 1 || items[0].Event == nil || items[0].Event.Type() != "theme" {
			t.Fatalf("split %d: %+v", split, items)
		}
	}
	if !bytes.Contains([]byte(encoded), conptyBytes) {
		t.Fatal("fixture does not contain the ConPTY record")
	}
}
