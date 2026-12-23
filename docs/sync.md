# Upstream sync record

The Linxira-OS TSP SDK is a fork of the Terminal Surface Protocol SDK. Upstream
is archived: its SDK now lives in
[`sdk/`](https://github.com/stencil-hq/tern/tree/main/sdk) of
[stencil-hq/tern](https://github.com/stencil-hq/tern), beside the host's own
source, and `stencil-hq/tern-sdk` is read-only. Read it for reference only; do
not import it wholesale.

Pre-fork history is left as it was. This file records each delta the fork took
after the last merge it made from upstream.

## `1744b93` (2026-12-15) to `a8267a4` (2026-12-20)

Upstream commits in the delta:

| Commit    | What upstream changed |
| --------- | --------------------------------------------------------------------------------------- |
| `c597706` | TypeScript-only slider `input` event; Luau plugin type updates (`plugins/tern.d.luau`) |
| `79c03c2` | `bars` multi-series / `stacked` / `yLog` charts, kitty release filtering, Go chunked paste, Go `Memo` |
| `a8267a4` | README: the repo moved to `stencil-hq/tern` `sdk/`; Go module deprecated |

### Ported, in all four SDKs

- **`bars` with several series, `stacked` and `yLog`.** Wire props (`stacked`,
  `yLog`) and builders are in Go (`ui.Chart.Stacked`/`YLog`), Python
  (`ui.chart(stacked=, y_log=)`), Rust (`Chart::stacked`/`y_log`) and
  TypeScript (`ChartProps.stacked`/`yLog`). The plain renderers read the same
  rule in all four: a `bars`/`line`/`area` chart renders one `label spark` line
  per multi-series entry, and its bare series as a single sparkline; on a
  `yLog` axis non-positive (and non-finite) values are gaps and the remaining
  values are compared on a log₁₀ scale.
- **Kitty key releases are dropped for every CSI final.** Upstream filtered
  event type 3 inside the `CSI u` decoder only, so `CSI 3;1:3~` and
  `CSI 1;5:3A` still produced keys. The fork filters releases once, from the
  modifier field, before the final is dispatched, in Python, Rust and
  TypeScript. Go already filtered every final; it now shares the test vector.
- **Go chunked paste decoding.** A bracketed paste fed in chunks used to
  rescan bytes it had already ruled out as the start of the paste end marker,
  which is quadratic in paste size. `KeyDecoder` now remembers the scan offset.

Every behavior above has one shared test vector asserted by all four languages
where the language has that layer; Go additionally asserts the chunked-paste
scan.

### Deferred

- **Slider `input` event (`InputEvent`, `onInput`, `input` prop, dispatch).**
  Deferred on purpose: upstream shipped it in TypeScript only (`c597706`), and
  the fork does not claim four-language parity for a semantic only one SDK
  implements. Taking the TypeScript half alone would make the same source
  behave differently per language, and the TSP hosts this fork targets do not
  emit `ev: "input"` today. Revisit when upstream (or the host) defines it for
  all four SDKs; port it in one change, wire types, handlers and tests
  together.
- **Luau plugin type-file changes.** `plugins/tern.d.luau` grew in `c597706`.
  It is not ported: see the plugins scope note below.

### Go-only, not a wire semantic

`tsp.Memo` (Go, `reconcile.go`) is a renderer optimization: it lets `Render` and
`Diff` reuse an unchanged subtree and its handlers, and it short-circuits
`diffTree`/`diffChildren` when nothing moved. The ops that reach the wire are
identical with or without it, so it is deliberately Go-only. The other SDKs
have no counterpart and none is planned.

## Plugins scope

Upstream's `plugins/` (148 files at `1744b93`: the example plugins, the
`widgets` library and `tern.d.luau`) is **not** synchronized. The fork's rename
commit `b49e6ab` dropped the plugin tree with the de-branding, and the earlier
"upstream trees, including `plugins/`, are synchronized in full" claim in the
README was wrong. What remains is the slice the fork actually needed to
de-brand, kept for reference:

- `plugins/tsp.d.luau` — the de-branded type definitions (`tern.d.luau`).
- `plugins/examples/word-hover/` — a complete window-only example.
- `plugins/examples/longrun/ui.luau`, `plugins/examples/longrun/pane.css` — a
  pane fragment.
- `plugins/examples/terraform/terraform.css` — a stylesheet fragment.

These are not installable as-is and are not a supported surface of this fork.
Restoring the full upstream plugin tree is separate work, and the files now
live in `stencil-hq/tern/sdk/plugins` anyway.

## Synced commits

- `1744b93` (2026-12-15) — merged into `main` on 2026-12-17.
- `a8267a4` (2026-12-20) — this delta, on `sync/upstream-a8267a4`.

The first formal release cut from this delta is `0.1.0` (see
[`RELEASING.md`](../RELEASING.md)). The `0.2.0` in the manifests before it was
inherited from upstream and was never published from this repository.
