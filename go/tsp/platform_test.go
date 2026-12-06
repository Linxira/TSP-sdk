package tsp

import (
	"bytes"
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestDefaultFraming pins the auto-detection rules: real Tern keeps APC,
// ConPTY (Windows or WSL) needs OSC, everything else keeps APC.
func TestDefaultFraming(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}
	for _, tc := range []struct {
		name string
		goos string
		env  map[string]string
		want Framing
	}{
		{"windows", "windows", nil, FramingOSC},
		{"windows other host", "windows", map[string]string{"TERM_PROGRAM": "vscode"}, FramingOSC},
		{"wsl", "linux", map[string]string{"WSL_DISTRO_NAME": "Ubuntu"}, FramingOSC},
		{"wsl interop", "linux", map[string]string{"WSL_INTEROP": "/run/WSL/1_interop"}, FramingOSC},
		{"linux", "linux", nil, FramingAPC},
		{"mac zeta", "darwin", map[string]string{"ZETA_TERMINAL": "1"}, FramingAPC},
		{"tern windows", "windows", map[string]string{"TERM_PROGRAM": "tern"}, FramingAPC},
		{"zeta tern windows", "windows", map[string]string{"TERM_PROGRAM": "tern", "ZETA_TERMINAL": "1"}, FramingOSC},
		{"zeta wave windows", "windows", map[string]string{"TERM_PROGRAM": "waveterm", "WAVETERM": `C:\Zeta\ZetaTerminal.exe`}, FramingOSC},
		{"wave linux", "linux", map[string]string{"TERM_PROGRAM": "waveterm", "WAVETERM": `C:\Wave\wave.exe`}, FramingAPC},
		{"zeta wave linux", "linux", map[string]string{"TERM_PROGRAM": "waveterm", "WAVETERM": `C:\Zeta\ZetaTerminal.exe`}, FramingAPC},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := defaultFraming(env(tc.env), tc.goos); got != tc.want {
				t.Fatalf("defaultFraming(%q, %s) = %q, want %q", tc.env, tc.goos, got, tc.want)
			}
		})
	}
}

// TestEncodeFraming checks both openers and that chunked OSC frames keep the
// ConPTY-safe prefix on every chunk.
func TestEncodeFraming(t *testing.T) {
	body := []byte(`{"q":"hello"}`)
	for _, tc := range []struct {
		framing Framing
		prefix  string
	}{
		{FramingAPC, apcPrefix},
		{FramingOSC, oscPrefix},
	} {
		out := EncodeWith(tc.framing, VerbQuery, nil, body, DefaultAPC, "")
		if !bytes.HasPrefix(out, []byte(tc.prefix+"q;")) || !bytes.HasSuffix(out, []byte(stTerm)) {
			t.Fatalf("%s: %q", tc.framing, out)
		}
	}

	chunked := EncodeWith(FramingOSC, VerbEvent, []Param{{Key: "a", Value: "1"}}, bytes.Repeat([]byte("x"), 25), 10, "7")
	if got := bytes.Count(chunked, []byte(oscPrefix)); got != 3 {
		t.Fatalf("chunked OSC frames %d: %q", got, chunked)
	}
	if bytes.Contains(chunked, []byte(apcPrefix)) {
		t.Fatalf("chunked OSC frame contains APC: %q", chunked)
	}
}

// TestSessionHandshakeFraming checks the hello query itself uses the chosen
// framing and that an invalid override fails before touching the terminal.
func TestSessionHandshakeFraming(t *testing.T) {
	for _, tc := range []struct {
		framing Framing
		prefix  string
	}{
		{FramingAPC, apcPrefix},
		{FramingOSC, oscPrefix},
	} {
		ft, opts := newTerm(t)
		opts.Framing = tc.framing
		s := connect(t, ft, opts)
		if got := s.Framing(); got != tc.framing {
			t.Fatalf("Framing() = %q, want %q", got, tc.framing)
		}
		if first := ft.firstFrame(); !strings.HasPrefix(first, tc.prefix+"q;") {
			t.Fatalf("hello frame %q, want prefix %q", first, tc.prefix)
		}
	}
	if _, err := Connect(context.Background(), Options{Framing: "bogus"}); err == nil || !strings.Contains(err.Error(), "unknown framing") {
		t.Fatalf("unknown framing error %v", err)
	}
}

// TestSessionAutoFraming checks the session applies the auto-detected
// framing, including OSC on a Windows host.
func TestSessionAutoFraming(t *testing.T) {
	for _, k := range []string{"TERM_PROGRAM", "ZETA_TERMINAL", "WAVETERM", "WSL_DISTRO_NAME", "WSL_INTEROP"} {
		t.Setenv(k, "")
	}
	want, prefix := FramingAPC, apcPrefix
	if runtime.GOOS == "windows" {
		want, prefix = FramingOSC, oscPrefix
	}
	ft, opts := newTerm(t)
	s := connect(t, ft, opts)
	if got := s.Framing(); got != want {
		t.Fatalf("Framing() = %q, want %q", got, want)
	}
	if got := DefaultFraming(); got != want {
		t.Fatalf("DefaultFraming() = %q, want %q", got, want)
	}
	if first := ft.firstFrame(); !strings.HasPrefix(first, prefix+"q;") {
		t.Fatalf("hello frame %q, want prefix %q", first, prefix)
	}
}

// TestBlobProfileLimits checks the Zeta limits and the configurable profile.
func TestBlobProfileLimits(t *testing.T) {
	if MaxBlob != 2<<20 || MaxMessage != 4<<20 {
		t.Fatalf("limits %d/%d", MaxBlob, MaxMessage)
	}
	if got := DefaultBlobProfile(); got != (BlobProfile{MaxBlob: MaxBlob, MaxMessage: MaxMessage}) {
		t.Fatalf("default profile %+v", got)
	}
	if _, _, err := EncodeBlob(make([]byte, MaxBlob+1), "image/png", DefaultAPC, "1"); !errors.Is(err, ErrBlobTooLarge) {
		t.Fatalf("oversized blob error %v", err)
	}
	data := make([]byte, MaxBlob)
	out, id, err := EncodeBlob(data, "image/png", DefaultAPC, "1")
	if err != nil {
		t.Fatal(err)
	}
	if id != BlobID(data) || len(out) > MaxMessage {
		t.Fatalf("max blob: id %s, message %d bytes", id, len(out))
	}

	small := BlobProfile{MaxBlob: 8, MaxMessage: 1 << 20}
	out, id, err = EncodeBlobWith(FramingOSC, small, []byte("12345678"), "text/plain", DefaultAPC, "1")
	if err != nil || id != BlobID([]byte("12345678")) {
		t.Fatalf("small profile: %s %v", id, err)
	}
	if !bytes.HasPrefix(out, []byte(oscPrefix+VerbBlob+";")) {
		t.Fatalf("small profile framing %q", out)
	}
	if _, _, err := EncodeBlobWith(FramingOSC, small, []byte("123456789"), "text/plain", DefaultAPC, "1"); !errors.Is(err, ErrBlobTooLarge) {
		t.Fatalf("small profile oversized: %v", err)
	}
	tight := BlobProfile{MaxBlob: 1024, MaxMessage: 16}
	if _, _, err := EncodeBlobWith(FramingAPC, tight, bytes.Repeat([]byte("x"), 32), "", DefaultAPC, "1"); !errors.Is(err, ErrMessageTooLarge) {
		t.Fatalf("tight message limit: %v", err)
	}
}

// TestSessionBlobProfileWiring checks Options.BlobProfile reaches the
// session and an oversized upload writes nothing.
func TestSessionBlobProfileWiring(t *testing.T) {
	ft, opts := newTerm(t)
	profile := BlobProfile{MaxBlob: 8, MaxMessage: 1 << 20}
	opts.BlobProfile = profile
	s := connect(t, ft, opts)
	if got := s.BlobProfile(); got != profile {
		t.Fatalf("BlobProfile() = %+v, want %+v", got, profile)
	}
	if _, err := s.Blob([]byte("123456789"), "text/plain"); !errors.Is(err, ErrBlobTooLarge) {
		t.Fatalf("oversized blob: %v", err)
	}
	ft.quiet()
	if _, err := s.Blob([]byte("12345678"), "text/plain"); err != nil {
		t.Fatal(err)
	}
	select {
	case m := <-ft.msgs:
		if m.verb != VerbBlob || m.body != "MTIzNDU2Nzg=" {
			t.Fatalf("blob %v", m)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no blob")
	}
}

// TestSessionBlobRejectsHostDrop checks a rejected blob writes nothing and is
// not remembered as sent.
func TestSessionBlobRejectsHostDrop(t *testing.T) {
	w := new(faultWriter)
	s := memorySession(w)
	s.blobProfile = BlobProfile{MaxBlob: 8, MaxMessage: 1 << 20}
	if _, err := s.Blob([]byte("123456789"), "text/plain"); !errors.Is(err, ErrBlobTooLarge) {
		t.Fatalf("oversized blob: %v", err)
	}
	if w.Len() != 0 || len(s.sent) != 0 {
		t.Fatalf("oversized blob wrote %q and sent %v", w.String(), s.sent)
	}
	id, err := s.Blob([]byte("12345678"), "text/plain")
	if err != nil || id != BlobID([]byte("12345678")) {
		t.Fatalf("small blob %s %v", id, err)
	}
	if w.Len() == 0 {
		t.Fatal("small blob wrote nothing")
	}

	w = new(faultWriter)
	s = memorySession(w)
	s.blobProfile = BlobProfile{MaxBlob: 1024, MaxMessage: 16}
	data := bytes.Repeat([]byte("x"), 32)
	id = BlobID(data)
	if _, err := s.Blob(data, ""); !errors.Is(err, ErrMessageTooLarge) {
		t.Fatalf("framed message limit: %v", err)
	}
	if w.Len() != 0 || s.sent[id] {
		t.Fatalf("rejected message wrote %q and sent %v", w.String(), s.sent)
	}
}
