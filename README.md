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
