# TSP SDK (Go-only branch)

Libraries for programs that draw native UI in a terminal pane over the
Terminal Surface Protocol (TSP). Hosts include Zeta Terminal. The wire format
stays compatible with existing TSP hosts.

## Maintenance strategy

`go/tsp/` is the **only actively maintained SDK** on this branch. The
TypeScript, Python and Rust SDKs are paused: their last maintained tree stays
on `main` and in the `0.1.0` release, and they are not required for a Go
release. They can be restored or translated later without changing the Go
module or the wire protocol.

A program describes its UI as a tree of nodes over TSP. The host lays it out,
draws it and animates it natively. Outside a TSP host the same program prints
plain text.

| Language | Path | Package | Status |
| --- | --- | --- | --- |
| Go | [`go/tsp/`](go/tsp) | `github.com/Linxira-OS/TSP-sdk/go/tsp` | **Active** |
| TypeScript | `typescript/` | `@linxiraos/tsp` | Paused on `main` |
| Python | `python/` | `tsp-sdk` | Paused on `main` |
| Rust | `rust/` | crate `tsp-sdk` | Paused on `main` |

[MIT](LICENSE).

## Repository-only consumption

This SDK is not published to npm, crates.io, PyPI or the Go module proxy.
Consume the Linxira-OS repository directly; releases are annotated tags
(`vX.Y.Z` and `go/tsp/vX.Y.Z` for the Go module) with source archives and
checksums on the GitHub Release; pin one instead of `main`. See
[`RELEASING.md`](RELEASING.md).

```sh
# Go (GOPROXY=direct if the proxy would otherwise intercept the Git path)
# go get github.com/Linxira-OS/TSP-sdk/go/tsp@v0.1.1   # tag go/tsp/v0.1.1

# TypeScript / Python / Rust: use `main` for the paused 0.1.1 trees.
```

For an offline checkout use a local path/submodule instead of a registry.

## Go SDK layers

- **Wire**: constants, messages in both directions, APC framing, chunking,
  `zeta-input`/ConPTY OSC 877 transport, key/paste input and blob bounds.
- **Nodes**: `Node`, `Nodes`, `View`, typed builders in `ui` and `el` for every
  TSP kind, handlers, reconciliation and `Memo`.
- **Session**: hello/open/frame/reply/event loop, plain-text fallback outside a
  TSP host, and platform input readers.
- **UI**: typed structs for every component kind, including time-aware
  `Elapsed` (`Age`, `Since`, `Stopped`, `Format`), `Section.Took`, tool/agent
  timing fields, waiting-sequence common props, tray/tape props, calendars and
  date pickers.

See [`go/tsp/README.md`](go/tsp/README.md) for the API guide and examples.

## Upstream tracking

The Go SDK is a Zeta fork of the Terminal Surface Protocol SDK. Upstream
history and the previous four-language sync record remain in
[`docs/sync.md`](docs/sync.md) (historical; the paused languages live on
`main`). The Go module keeps the fork's TSP names and transport features.

## Releases

- `0.1.0` — first formal release (`go/tsp/v0.1.0`).
- `0.1.1` — Go-only maintenance line release; see
  [`docs/release-notes/0.1.1.md`](docs/release-notes/0.1.1.md).
