# TSP SDK

Libraries for programs that draw native UI in a terminal pane over the Terminal Surface Protocol (TSP). Hosts include Zeta Terminal. The wire format stays compatible with existing Tern Surface Protocol hosts.

## Surface Protocol SDKs

A program describes its UI as a tree of nodes over TSP. The host lays it out, draws it and animates it natively. Outside a TSP host the same program prints plain text.

The wire protocol follows the Tern Surface Protocol spec, which the original Tern project publishes; this repository does not vendor it yet.

Every SDK `dashboard` example lays an app out as a page: a head row, a `stats` strip, `tabs` between views, and a full-width selectable `table` beside the selected item's `card`.

| Language | Path | Package |
| --- | --- | --- |
| Rust | [`rust/`](rust) | crate `tsp-sdk` |
| Python | [`python/`](python) | `tsp-sdk` |
| Go | [`go/tsp/`](go/tsp) | `github.com/Linxira-OS/TSP-sdk/go/tsp` |
| TypeScript | [`typescript/`](typescript) | `@linxiraos/tsp` |

[MIT](LICENSE).

## Repository-only consumption

This SDK is not published to npm, crates.io, PyPI or the Go module proxy. Consume
the Linxira-OS repository directly; `@linxiraos/tsp`, `tsp-sdk` and the Go module
path are local identifiers, not registry promises.

```sh
# TypeScript (Bun; `prepare` builds dist from a Git checkout)
bun add git+https://github.com/Linxira-OS/TSP-sdk.git#main

# Rust (root Cargo workspace selects rust/Cargo.toml)
# Cargo.toml:
# tsp-sdk = { git = "https://github.com/Linxira-OS/TSP-sdk", package = "tsp-sdk" }

# Go (GOPROXY=direct if the proxy would otherwise intercept the Git path)
# go get github.com/Linxira-OS/TSP-sdk/go/tsp

# Python (Git URL; no PyPI release)
# pip install "tsp-sdk @ git+https://github.com/Linxira-OS/TSP-sdk.git#subdirectory=python"
```

For an offline checkout use a local path/submodule instead of a registry. The
TypeScript package has `private: true`, and the Rust crate has `publish = false`;
these are intentional.

## Fork scope

This fork is the Zeta fork of the Tern Surface Protocol SDK. The upstream
`plugins/` tree was removed with the SDK fork: plugins are a Zeta product surface,
not part of the wire SDK. Do not re-add registry packaging or upstream plugin
trees here. The protocol itself remains wire-compatible with Tern hosts.

## Upstream tracking

Synced 2026-12-14 against `stencil-hq/tern-sdk`:

- Local fork point: `9a8766b` (2026-11-30).
- Upstream latest synced: `62e3b48` (2026-12-14).
- No upstream tags or releases after `go/tern/v0.2.0` (`7c99780`, 2026-10-31).

The 2026-12-14 sync merged `62e3b48` into `main`. The fork keeps its names
(`@linxiraos/tsp`, `tsp_sdk`, `tsp-sdk`, `go/tsp`) and its Zeta changes: the
`zeta-input` transport with key and paste events, ConPTY OSC 877 framing,
input chunk reassembly, and the local window/range semantics. The merge took
upstream's `inline`/`inPlace` surface support, the newer prop types and the
`range` event.

Upstream feature sync is **active** again: port features on the usual branch
and review path. Security, data-loss and protocol correctness fixes take
priority over feature work.

The fork remains at 0.2.0 with repository-only consumption unchanged.
