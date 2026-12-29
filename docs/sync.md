# Upstream sync record

> Historical record for the four-language `main` line. The `go-only` branch
> maintains only `go/tsp/`; the TypeScript, Python and Rust trees are paused
> there and remain available on `main`.

The Linxira-OS TSP SDK is a fork of the Terminal Surface Protocol SDK. Upstream
moved from the archived `stencil-hq/tern-sdk` to
[`sdk/`](https://github.com/stencil-hq/tern/tree/main/sdk) of
[stencil-hq/tern](https://github.com/stencil-hq/tern); `stencil-hq/tern-sdk` is
read-only. The fork syncs from `stencil-hq/tern` `sdk/`; read the old repository
for history only.

Pre-fork history is left as it was. This file records each delta the fork took
after the last merge it made from upstream.

## `v1.0.5` (`84aa0507`, 2026-12-27) to `v1.0.7` (`e66a2e03`, 2026-12-29)

The new baseline is the light-weight tag `v1.0.7` on commit
`e66a2e03e3953996fdecf3edcadeae647b37aa78` (2026-12-29, released as Tern
1.0.7). This delta covers every `sdk/` commit after `v1.0.5`; the fork's four
trees were merged onto the fork layout and identity.

Upstream commits in the delta, grouped by what changed:

| Commit(s) | What upstream changed |
| --------- | --------------------------------------------------------------------------------------- |
| `ac0ba73` | `basis` accepts `"<n>ch"` and `"<n>lines"` through the same `Extent` as `min`/`max` in Go, Python, Rust and TypeScript, so a wrapping row lays out by each viewer's own width |
| `19aadcca` | Slider `input` event (`InputEvent`, `onInput`, `input` prop, dispatch) in TypeScript and host-side slider input while dragging; the TypeScript half was already present in upstream `v1.0.5` and the fork now ports the semantic to all four SDKs |
| `27455111`, `f5889d8f` | Upstream 1.0.6 and 1.0.7 release version bumps (not taken: the fork keeps its own names, URLs and prepares `0.1.1`) |

### Ported, in all four SDKs

- **`basis` in character cells and lines.** Go (`BasisCh`/`BasisLines`),
  Python (`Extent` on `BaseProps.basis`), Rust (`Basis::Ch`/`Basis::Lines`)
  and TypeScript (`Extent` on `CommonProps.basis`) accept `"<n>ch"` and
  `"<n>lines"` and serialize them as written (`"60ch"`, `"2.5lines"`).
  `"content"` and fractional bases are unchanged. Go, Rust and Python carry
  tests; TypeScript's types and JSX/builder pass-through are covered in the
  JSX tests.
- **Slider `input` event.** All four SDKs accept the slider `input` prop,
  decode `ev: "input"` (`sf`, `id`, optional `value` as a number or
  `[lo, hi]`), expose a handler (`onInput` in TypeScript, `OnInput` in Go,
  `on_input` in Python, `.on_input` in Rust), and route the event to its node.
  Attaching the handler sets `input: true` when the node did not name `input`
  itself; an explicit `input: false` is preserved. TypeScript matches
  upstream `19aadcca`/`v1.0.7`; Go names the event `InputEvent` because
  `tsp.Input` is already the session's input interface, and Rust exposes
  `wire::Input` beside the session `Input` enum. Tests cover decoding, the
  prop/handler defaults and routing in each language.
- **Fork addition: `zeta-input` feature constants.** TypeScript already named
  `zeta-input`; Go (`FeatureZetaInput`, `TermFeatureZetaInput`), Python
  (`PROGRAM_FEATURES`, `TERMINAL_FEATURES`, `ProgramFeature`) and Rust
  (`feature::ZETA_INPUT`) now name the fork's addressed-input feature beside
  `edit`/`undo`/`send`, with focused tests.

### Deferred / not taken

- **Luau plugin type-file changes.** Still not ported: see the plugins scope
  note below.
- **Upstream release housekeeping.** The fork keeps its own names, URLs and
  `0.1.1` manifests; no release or tag was cut from this working tree.

### Fork features preserved

The sync keeps the fork's TSP names, its de-branding, the `zeta-input`
transport with key and paste events, ConPTY OSC 877 framing, input chunk
reassembly, the local window/range semantics and Go-only `Memo`; the
`typescript/src/input.ts` parser continues to combine the fork transport and
chunk-reassembly state with upstream's clipboard and trailing-ESC handling.

## `9ff207ee` (upstream `a8267a4`, 2026-12-20) to `v1.0.5` (`84aa0507`, 2026-12-27)

Upstream's last synced SDK content was `9ff207ee` in `stencil-hq/tern`
(the source commit of `79c03c2` in the archived `tern-sdk`); `a8267a4` only
moved the repository home. The new baseline is the light-weight tag `v1.0.5`
on commit `84aa0507dc7dad5b877e842c9c36de5a0a46bbef` (2026-12-27, released as
Tern 1.0.5). This delta covers every `sdk/` commit after `9ff207ee`; the
fork's four trees were merged onto the fork layout and identity.

Upstream commits in the delta, grouped by what changed:

| Commit(s) | What upstream changed |
| --------- | --------------------------------------------------------------------------------------- |
| `7b6d5275`, `7271dc81`, `08850986`, `5cc30f15` | OSC 5522 clipboard packets (`Item.Clipboard` / `Clipboard` / `SessionInput`) in TypeScript, Python and Go (Rust already had them), broken off by a control byte and dropped after 2 s idle; held Escape released before every message |
| `01f4bb3c`, `0ae1df99` | Incomplete key/input sequences scanned once, in TypeScript, Go and Python |
| `75dfc997`, `d8f0f27d`, `f3841be3`, `2f23a11e`, `77bac487`, `8c32f541`, `fbd78aae` | Kitty shifted subparameters and associated text, control-code filtering, keyless IME text, SS3 keypad Enter, private-use ranges and Alt+Escape flush across TypeScript, Python, Rust and Go |
| `950c4e01`, `8ade7570`, `87ec1ba8`, `4561bd79`, `b729b5bd`, `18ee2d76`, `b1d529e0`, `929a8b53`, `39c16b27`, `791817b6` | modifyOtherKeys, tmux modified F3 / cursor reports, malformed key reports, UTF-8 validation, kitty Meta bit and Go kitty backspace/F13–F20 |
| `1c9bb1e8`, `d19551b8`, `9e74abc9`, `84aa0507`, `b9f37544` | Refused verbs, parameters and chunk ids that break framing; chunk cuts around long parameters; linear-time chunking/chunk scans |
| `2ec06484`, `9ea2f429`, `0d393f4d`, `6e9c1591` | Preserved input order through frame errors and nested queries; late/failed blob query answers in Python, Rust and TypeScript |
| `f97ea014`, `23542988`, `605d2114`, `76bb91ce`, `6ba1b650`, `ae5adc5f`, `a1af3f29`, `67415d23`, `3873158d`, `a522316b`, `b031e9e8` | Plain-text fixes: strip ANSI/C1/DCS/SOS/PM/APC escapes and controls from every kind; bounded shell depth (64) and OTP length; non-finite numbers; negative/non-finite bar sizes; long series/output; own-key lookups in TypeScript |
| `f24b7bc3`, `a2eaa970` | `picker-tap` terminal feature and picker `tap` prop (`activate`/`select`) in all four SDKs |
| `3aec46c3` | Editor viewport and line-annotation props (`highlight`, `nowrap`, `topline`, `followCursor`, `gutter`, `virt`) in Rust and TypeScript |
| `307ed669` | Hello replies with unusable `apc`/`credits` fall back to defaults (TypeScript; Go/Python already did) |
| `d8691836`, `ca59a2ae` | Go: closed session does not arm terminal modes; invalid input descriptors stop polling |
| `67e548ca`, `051db6c5`, `fd4e0778`, `9f6b5a5c`, `58b837d3` | Upstream release/version/repository-housekeeping (not taken: the fork keeps its own names, URLs and `0.1.0` manifests) |

### Ported, in all four SDKs

- **OSC 5522 clipboard packets.** All four parsers split them out; a control
  byte before BEL/ST breaks a packet off and becomes input, and an unfinished
  packet is abandoned after 2 s without input. Sessions expose clipboard
  packets to programs (`Clipboard`/`Input::Clipboard`/`SessionInput`), and a
  held Escape is released before messages. Tests were added in each language.
- **Key decoding.** The shared vectors (modifyOtherKeys, tmux modified F3
  versus cursor reports, Alt+Escape flushing and the lone introducer, SS3
  keypad Enter, kitty shifted subparameters, associated text and control
  filtering, private-use ranges, malformed/huge parameters, kitty Meta bit)
  are implemented in TypeScript, Python, Rust and Go; Go also gained the
  shared parsing/filtering rules and Alt+Escape sequence handling beyond
  upstream's Go-only commits.
- **Wire framing safety.** Go, Python and TypeScript refuse verbs, parameters,
  mime types and chunk ids that break framing; Rust gained the same check
  (`Error::InvalidMessage`, plus validation in `Blob::new`/`Encoder::encode`)
  so no SDK can smuggle an ESC out of a message. Long-parameter chunk cuts are
  linear in all four languages.
- **Plain text.** Escape/control stripping, bounded shell depth, OTP length,
  non-finite numbers, bars/sparklines/rules and long-series handling follow the
  upstream fixes; Rust also clamps shell depth to 64.
- **Hello limits.** `apc`/`credits` below 1 fall back to defaults in all four
  (Go/Python already did; TypeScript and Rust now do).
- **Picker tap.** `picker-tap` and the picker `tap` prop are in all four
  builders and wire feature lists.
- **Editor viewport props.** Rust and TypeScript carry the upstream props;
  Go (`ui.Editor`) and Python (`ui.editor`) expose the same wire props
  (`highlight`, `nowrap`, `topline`, `followCursor`, `gutter`, `virt`) so the
  four builders do not drift.
- **Tests.** Upstream's 18 new test files (Go 5, Python 4, Rust 3, TypeScript
  6) are included and wired into the fork's language test commands; Rust's
  standalone `Cargo.toml` registers the new test targets explicitly.

### Deferred

- **Slider `input` event (`InputEvent`, `onInput`, `input` prop, dispatch).**
  Deferred at `v1.0.5`: upstream defined it only in TypeScript (`c597706`
  and the host-side slider input in `19aadcca`); Go, Python and Rust had no
  `InputEvent`/`onInput`/`input` prop. Taking the TypeScript half alone would
  make the same source behave differently per language, and the TSP hosts
  this fork targets did not emit `ev: "input"` at the time. Ported in all four
  SDKs in the `v1.0.7` delta above.
- **Luau plugin type-file changes.** `plugins/tern.d.luau` and the plugin
  docs grew upstream; not ported: see the plugins scope note below.
- **Upstream release housekeeping.** The fork keeps `0.1.0` manifests and
  TSP repository URLs; no release or tag was cut from this sync branch.

### Fork features preserved

The sync keeps the fork's TSP names (`@linxiraos/tsp`, `tsp-sdk`, `tsp_sdk`,
`go/tsp`), its de-branding, the TypeScript `zeta-input` key and paste events
with their nonce-authenticated bracketed-paste transport, Go's ConPTY OSC 877
framing (`EncodeWith`/`Framing`), Go and TypeScript inbound chunk reassembly,
Go's blob profile bounds, the local window/range semantics in all four SDKs,
and Go-only `Memo` (a renderer optimization with no wire effect). The
`typescript/src/input.ts` parser combines the fork transport/chunk-reassembly
state with upstream's clipboard and trailing-ESC handling; `wire.ts` keeps the
fork's `zeta-input` feature while taking upstream's framing validation and
linear chunking. Python's Windows pipe reader gained a brief zero-timeout
grace so the new upstream `poll(0)` tests behave like the POSIX reader.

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
Restoring the full upstream plugin tree is separate work; the files live in
`stencil-hq/tern/sdk/plugins` and upstream moved the canonical type file to
its host app (`app/tern-plugins/types/tern.d.luau`) during this delta.

## Synced commits

- `1744b93` (2026-12-15) — merged into `main` on 2026-12-17.
- `a8267a4` (2026-12-20) — previous delta, on `sync/upstream-a8267a4`.
- `v1.0.5` (`84aa0507`, 2026-12-27) — merged into `main` on 2026-12-27
  (`5a69691`).
- `v1.0.7` (`e66a2e03`, 2026-12-29) — this delta, prepared in the `0.1.1`
  working tree; no release or tag was cut from it yet.

The first formal release cut from the `a8267a4` delta is `0.1.0` (see
[`RELEASING.md`](../RELEASING.md)). The `0.2.0` in the manifests before it was
inherited from upstream and was never published from this repository; the
`v1.0.5` sync kept the `0.1.0` manifests, and the `v1.0.7` delta prepares
`0.1.1` without cutting a release.
