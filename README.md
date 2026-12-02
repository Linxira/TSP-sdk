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
