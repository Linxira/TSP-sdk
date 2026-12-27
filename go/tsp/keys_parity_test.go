package tsp

import (
	"reflect"
	"strings"
	"testing"
)

// decodeKeys decodes data as one stream (or split at split when >= 0) and
// flushes, collecting every key.
func decodeKeys(data string, split int) []Key {
	var d KeyDecoder
	if split < 0 {
		out := d.Feed([]byte(data))
		return append(out, d.Flush()...)
	}
	out := d.Feed([]byte(data[:split]))
	out = append(out, d.Feed([]byte(data[split:]))...)
	return append(out, d.Flush()...)
}

func checkKeyVector(t *testing.T, name, input string, want []Key) {
	t.Helper()
	if got := decodeKeys(input, -1); !reflect.DeepEqual(got, want) {
		t.Errorf("%s: whole = %#v, want %#v", name, got, want)
	}
	for split := 1; split < len(input); split++ {
		if got := decodeKeys(input, split); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: split %d = %#v, want %#v", name, split, got, want)
		}
	}
}

func TestKeyDecoderSharedVectors(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  []Key
	}{
		{"kitty shifted digit", "\x1b[49;2u", []Key{{Name: "!", Text: "!", Shift: true}}},
		{"kitty shifted subparameter", "\x1b[49:33;2u", []Key{{Name: "!", Text: "!", Shift: true}}},
		{"kitty shifted punctuation", "\x1b[47;2u", []Key{{Name: "?", Text: "?", Shift: true}}},
		{"kitty shifted letter", "\x1b[97:65;2u", []Key{{Name: "a", Text: "A", Shift: true}}},
		{"kitty uppercase base", "\x1b[65u", []Key{{Name: "a", Text: "A"}}},
		{"kitty associated text single", "\x1b[97;1;98u", []Key{{Name: "b", Text: "b"}}},
		{"kitty associated text multi", "\x1b[97;1;104:105u", []Key{{Name: "a", Text: "hi"}}},
		{"kitty empty associated text", "\x1b[97;1;u", []Key{{Name: "a", Text: "a"}}},
		{"kitty ctrl suppresses text", "\x1b[97;5u", []Key{{Name: "a", Ctrl: true}}},
		{"kitty alt suppresses text", "\x1b[97;3u", []Key{{Name: "a", Alt: true}}},
		{"kitty meta suppresses text", "\x1b[97;9u", []Key{{Name: "a", Meta: true}}},
		{"kitty super meta", "\x1b[97;33u", []Key{{Name: "a", Meta: true}}},
		{"kitty lock keeps shift false", "\x1b[97;65u", []Key{{Name: "a", Text: "a"}}},
		{"kitty keypad digit", "\x1b[57399u", []Key{{Name: "0", Text: "0"}}},
		{"kitty keypad shifted", "\x1b[57399;2u", []Key{{Name: "0", Text: "0", Shift: true}}},
		{"kitty keypad equals", "\x1b[57415u", []Key{{Name: "=", Text: "="}}},
		{"kitty backspace 8", "\x1b[8u", []Key{{Name: "backspace"}}},
		{"kitty f13 text", "\x1b[57376;1;120u", []Key{{Name: "f13", Text: "x"}}},
		{"kitty keyless IME", "\x1b[0;;228u", []Key{{Name: "ä", Text: "ä"}}},
		{"kitty keyless multi", "\x1b[0;;20320:22909u", []Key{{Name: "你", Text: "你好"}}},
		{"kitty assoc controls filtered", "\x1b[97;5;1u", []Key{{Name: "a", Ctrl: true}}},
		{"kitty shifted control falls back", "\x1b[97:3;2u", []Key{{Name: "a", Text: "A", Shift: true}}},
		{"kitty shifted DEL falls back", "\x1b[49:127;2u", []Key{{Name: "!", Text: "!", Shift: true}}},
		{"kitty invalid shifted falls back", "\x1b[97:55296;2u", []Key{{Name: "a", Text: "A", Shift: true}}},
		{"modifyOther ctrl enter", "\x1b[27;5;13~", []Key{{Name: "enter", Ctrl: true}}},
		{"modifyOther shift letter", "\x1b[27;2;97~", []Key{{Name: "a", Text: "A", Shift: true}}},
		{"modifyOther ctrl letter", "\x1b[27;5;65~", []Key{{Name: "a", Ctrl: true, Shift: true}}},
		{"modifyOther zero padded", "\x1b[027;2;65~", []Key{{Name: "a", Text: "A", Shift: true}}},
		{"modifyOther powerline", "\x1b[27;5;57504~", []Key{{Name: "\ue0a0", Ctrl: true}}},
		{"cursor report dropped", "\x1b[12;40R", nil},
		{"tmux F3 shift", "\x1b[1;2R", []Key{{Name: "f3", Shift: true}}},
		{"SS3 F3", "\x1bOR", []Key{{Name: "f3"}}},
		{"SS3 keypad enter", "\x1bOM", []Key{{Name: "enter"}}},
		{"alt escape then key", "\x1b\x1ba", []Key{{Name: "escape", Alt: true}, {Name: "a", Text: "a"}}},
		{"alt escape then up", "\x1b\x1b[A", []Key{{Name: "up", Alt: true}}},
		{"alt escape then f1", "\x1b\x1bOP", []Key{{Name: "f1", Alt: true}}},
		{"alt escape then shift tab", "\x1b\x1b[Z", []Key{{Name: "tab", Alt: true, Shift: true}}},
		{"alt escape then literal bracket", "\x1b\x1b[", []Key{{Name: "escape", Alt: true}, {Name: "[", Text: "["}}},
		{"alt escape then literal O", "\x1b\x1bO", []Key{{Name: "escape", Alt: true}, {Name: "o", Text: "O", Shift: true}}},
		{"paste after alt escape", "\x1b\x1b[200~hello\x1b[201~", []Key{{Name: "paste", Text: "hello"}}},
	}
	for _, c := range cases {
		checkKeyVector(t, c.name, c.input, c.want)
	}
}

func TestKeyDecoderDroppedVectors(t *testing.T) {
	for _, input := range []string{
		"\x1b[97;1:3u",
		"\x1b[97;1:03u",
		"\x1b[97;1:3:1u",
		"\x1b[1;1:03A",
		"\x1b[57344u",
		"\x1b[55296u",
		"\x1b[1114112u",
		"\x1b[128u",
		"\x1b[0u",
		"\x1b[0;1u",
		"\x1b[0;;1u",
		"\x1b[27;5:3;13~",
		"\x1b[27;5~",
		"\x1b[27;5;57344~",
		"\x1b[27;5;57454~",
		"\x1b[27;5;0~",
		"\x1b\x1b[1;5",
	} {
		if got := decodeKeys(input, -1); len(got) != 0 {
			t.Errorf("%q produced %#v, want none", input, got)
		}
	}
}

func TestKeyDecoderHugeInputsDoNotRaise(t *testing.T) {
	huge := strings.Repeat("9", 5000)
	zeros := strings.Repeat("0", 5000)
	if got := decodeKeys("\x1b["+huge+"u", -1); len(got) != 0 {
		t.Errorf("huge code produced %#v", got)
	}
	if got := decodeKeys("\x1b[97;1;"+huge+"u", -1); !reflect.DeepEqual(got, []Key{{Name: "a", Text: "a"}}) {
		t.Errorf("huge text = %#v", got)
	}
	if got := decodeKeys("\x1b[97;1:"+zeros+"3u", -1); len(got) != 0 {
		t.Errorf("zero padded release produced %#v", got)
	}
	if got := decodeKeys("\x1b["+zeros+"97;2u", -1); !reflect.DeepEqual(got, []Key{{Name: "a", Text: "A", Shift: true}}) {
		t.Errorf("zero padded code = %#v", got)
	}
	if got := decodeKeys("\x1b[97;1;"+zeros+"65:66u", -1); !reflect.DeepEqual(got, []Key{{Name: "a", Text: "AB"}}) {
		t.Errorf("zero padded text = %#v", got)
	}
}
