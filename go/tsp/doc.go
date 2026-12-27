// Package tsp lets a program running in a terminal pane talk to the host over
// the Terminal Surface Protocol (TSP): it describes its UI as a tree of nodes,
// and the host lays it out, draws and animates it natively. Outside a TSP host the
// same program falls back to plain text.
//
// The package has six layers, each usable without the ones above it:
//
//   - Wire: constants, messages in both directions, Encode (APC framing)
//     and EncodeWith (APC or OSC 877), EncodeBlob with the host's blob
//     profile, SplitMessage and DecodeEvent.
//   - Input: Parser splits TSP replies, events, OSC 5522 clipboard packets
//     and DA1 answers out of the pty's input; KeyDecoder turns the rest into
//     Keys.
//   - Nodes: Node, Nodes and View, with Handlers attached to nodes. Typed
//     builders for every kind live in package ui, and for el tags in
//     package el.
//   - Reconcile: Reconciler diffs views into frame ops with ids derived
//     from keys, exactly as the host's plugin worker does.
//   - Session: Connect does the hello handshake in raw mode; Session.Open
//     opens surfaces whose Render keeps to credit-based flow control;
//     Session.Next and Session.Run read keys, clipboard packets and
//     unhandled events, running node handlers on the reading goroutine;
//     Session.Close restores the terminal.
//   - Helpers: Print shows a static view kept in the scrollback, Ask shows
//     a form and returns its answer, Plain renders a view as text.
//
// A minimal program:
//
//	s, err := tsp.Connect(ctx, tsp.Options{})
//	if errors.Is(err, tsp.ErrUnsupported) {
//		fmt.Print(tsp.Plain(view, 0))
//		return
//	}
//	defer s.Close()
//	sf, _ := s.Open(tsp.SurfaceOptions{Mode: tsp.Flow})
//	_ = sf.Render(tsp.Main(ui.Card{Head: ui.T("Deploy"), Status: ui.Running}))
//	_ = s.Run(ctx, func(in tsp.Input) error {
//		if k, ok := in.(tsp.Key); ok && k.Is("escape") {
//			return tsp.ErrStop
//		}
//		return nil
//	})
//
// Environment: TSP_ENABLE=0 never speaks TSP; TSP_RECORD=<file> appends
// every TSP message as JSONL for the host's surface-play; STY and ZELLIJ turn
// TSP off (screen and zellij swallow it); inside tmux (TMUX) a session
// connects only while the host draws that tmux session (its @tsp option).
// Output uses OSC 877 behind stock ConPTY (Windows and WSL) and APC elsewhere.
// Options.Framing overrides that choice.
package tsp
