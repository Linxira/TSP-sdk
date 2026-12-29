# Releasing the TSP SDK (Go-only branch)

The fork ships from Git, not from a registry: nothing is uploaded to npm,
PyPI, crates.io or the Go module proxy. A release is an annotated tag plus a
GitHub Release carrying source archives and checksums.

## Active line: Go only

This branch maintains only `go/tsp/`. The TypeScript, Python and Rust SDKs are
paused on `main`; a Go release no longer waits for their suites or ships their
archives. Restore them later without changing the Go module path or tags.

## Next release: `0.1.1`

`0.1.1` is the Go-only line's next release. It includes the Go port of the
upstream `v1.0.7` sync (`basis` cells/lines and slider `input` event parity),
the fork's `zeta-input` feature constants, `Elapsed.Since` for absolute-age
timers, `Section.Took`, and expanded typed props for waiting/tool/agent/tray
components. It also fixes the negative `Elapsed.Age` countdown semantics used
by approval/ask/hook dialogs.

No tag or GitHub Release has been cut from this working tree yet.

## Versioning

The Go module is tagged at its own module path from the release commit:

```sh
git tag -a v0.1.1        -m "TSP SDK 0.1.1"
git tag -a go/tsp/v0.1.1 -m "TSP SDK Go 0.1.1"
```

`vX.Y.Z` drives the GitHub Release workflow and the source archive;
`go/tsp/vX.Y.Z` is what `go get` reads:

```sh
go get github.com/Linxira-OS/TSP-sdk/go/tsp@v0.1.1
```

The `-go` archive attached to the Release is informational, not what `go get`
reads. Zeta consumes a released tag or commit — never `main`.

## Gates

A release requires the Go suite to pass; the workflow's `release` job needs
`go`, so a failing suite stops the release before assets are built. By hand:

```sh
cd go/tsp
go test ./...
go vet ./...
```

## What a release contains

`release.yml` runs on an annotated `v*` tag push, or on `workflow_dispatch`
with a tag name (`dry_run` defaults to `true` there). It checks the tag is
annotated and matches `vX.Y.Z`, then attaches:

- `tsp-sdk-<version>-source.tar.gz` — the whole Go-only tree at the tag.
- `tsp-sdk-<version>-go.tar.gz` — `go/tsp/` rooted for the Go module.
- `SHA256SUMS` — checksums of the archives.

Only the `release` job gets `contents: write`; the test job is read-only and
no registry tokens exist in the workflow. Release notes come from
`docs/release-notes/<version>.md` when present, else GitHub's generated notes.

## Owner commands for `0.1.1` (after review)

```sh
# 1. Commit on the go-only branch.
git checkout go-only

# 2. Tag the release commit (both tags, same commit).
git tag -a v0.1.1        -m "TSP SDK 0.1.1"
git tag -a go/tsp/v0.1.1 -m "TSP SDK Go 0.1.1"

# 3. Push the branch and both tags. Pushing v0.1.1 starts the release.
git push origin go-only
git push origin v0.1.1 go/tsp/v0.1.1

# Dry run instead of a tag push:
#   gh workflow run release.yml --ref go-only -f tag=v0.1.1 -f dry_run=true
```
