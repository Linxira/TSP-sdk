# TSP SDK

Libraries for programs that draw native UI in a terminal pane over the Terminal Surface Protocol (TSP). Hosts include Zeta Terminal. The wire format stays compatible with existing TSP hosts.

## Surface Protocol SDKs

A program describes its UI as a tree of nodes over TSP. The host lays it out, draws it and animates it natively. Outside a TSP host the same program prints plain text.

The wire protocol follows the Terminal Surface Protocol (TSP) spec; this repository does not vendor the spec yet.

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
path are local identifiers, not registry promises. Releases are annotated tags
(`vX.Y.Z`, and `go/tsp/vX.Y.Z` for the Go module) with source archives and
checksums on the GitHub Release; pin one instead of `main`. See
[`RELEASING.md`](RELEASING.md).

```sh
# TypeScript (Bun; `prepare` builds dist from a Git checkout)
bun add git+https://github.com/Linxira-OS/TSP-sdk.git#v0.1.1

# Rust (root Cargo workspace selects rust/Cargo.toml)
# Cargo.toml:
# tsp-sdk = { git = "https://github.com/Linxira-OS/TSP-sdk", package = "tsp-sdk", tag = "v0.1.1" }

# Go (GOPROXY=direct if the proxy would otherwise intercept the Git path)
# go get github.com/Linxira-OS/TSP-sdk/go/tsp@v0.1.1   # tag go/tsp/v0.1.1

# Python (Git URL; no PyPI release)
# pip install "tsp-sdk @ git+https://github.com/Linxira-OS/TSP-sdk.git@v0.1.1#subdirectory=python"
```

For an offline checkout use a local path/submodule instead of a registry. The
TypeScript package has `private: true`, and the Rust crate has `publish = false`;
these are intentional.

## Fork scope

This fork is the Zeta fork of the Terminal Surface Protocol SDK. The four SDKs
under `rust/`, `python/`, `go/tsp/` and `typescript/` are synchronized with
upstream. Upstream's `plugins/` tree is **not** synchronized: this fork keeps
only the de-branded type file `plugins/tsp.d.luau` and the few example
fragments it needed, so `plugins/` here is reference material and is not
installable. Registry packaging remains disabled because this repository is
consumed directly from Git. The fork keeps its TSP names (`@linxiraos/tsp`,
`tsp_sdk`, `tsp-sdk`, `go/tsp`) and its Zeta changes: the `zeta-input`
feature and transport with key and paste events (named feature constants in
all four SDKs, transport in TypeScript), ConPTY OSC 877 framing, input chunk
reassembly, and the local window/range semantics. The protocol itself remains
wire-compatible with TSP hosts.

## Upstream tracking

Upstream moved from the archived `stencil-hq/tern-sdk` to
[`sdk/`](https://github.com/stencil-hq/tern/tree/main/sdk) of
[stencil-hq/tern](https://github.com/stencil-hq/tern); this fork syncs from
there. See [`docs/sync.md`](docs/sync.md) for the per-commit record.

- Local fork point: `9a8766b` (2026-11-30).
- Last upstream merge into `main`: `5a69691` (2026-12-27).
- Last upstream delta in this fork: `v1.0.7` (`e66a2e03`, 2026-12-29),
  prepared in the `0.1.1` working tree.
- Upstream's current tag is `v1.0.7` (2026-12-29); the fork's manifests are at
  `0.1.1` for the next release.

The `1744b93` merge took upstream's picker anchor/search/modal and
`AtCaretQuery`/`AnchorComposer` (Go), image children (Go), `diff.stream`,
`tool.expired` (TypeScript), and the `actions.outside` documentation updates.
The `c597706..a8267a4` delta added `bars` multi-series/`stacked`/`yLog` charts
and kitty/paste key fixes in all four SDKs. The `v1.0.5` sync added OSC 5522
clipboard packets, key/input decoding and wire-framing fixes, plain-text
hardening, `picker-tap` and editor viewport props in all four SDKs. The
`v1.0.7` delta adds `"<n>ch"`/`"<n>lines"` `basis` sizes in all four SDKs and
completes slider `input` event parity (`input` prop, `ev: "input"`,
`InputEvent`/`Input`, and the `onInput`/`OnInput`/`on_input`/`.on_input`
handler in each language; attaching the handler sets `input: true` unless the
node names it). `zeta-input` is now named in all four SDKs as a program and
terminal feature. `docs/sync.md` lists what was ported, deferred and why.

Upstream feature sync is **active**: port features on the usual branch and
review path. Security, data-loss and protocol correctness fixes take priority
over feature work.

The fork's first formal release was `0.1.0`; `0.1.1` is prepared as the next
release — see [`RELEASING.md`](RELEASING.md) and
[`docs/release-notes/0.1.1.md`](docs/release-notes/0.1.1.md).

