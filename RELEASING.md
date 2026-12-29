# Releasing the TSP SDK

The fork ships from Git, not from a registry: `@linxiraos/tsp` stays
`private: true`, the `tsp-sdk` crate keeps `publish = false`, and nothing is
uploaded to npm, PyPI, crates.io or the Go module proxy. A release is an
annotated tag plus a GitHub Release carrying source archives and checksums.

## First release: `0.1.0`

`0.1.0` is the fork's first formal release. Three things are worth stating
plainly, because the manifests look older than they are:

- The tree previously carried `0.2.0` manifests inherited from the upstream
  `tern-sdk` fork. They were never released here: no `@linxiraos/tsp`,
  `tsp-sdk` (Python or Rust) or Go module artifact has ever been published
  from this repository, and this repository is still consumed straight from
  Git.
- The existing `go/tern/v0.1.0` and `go/tern/v0.2.0` tags belong to the old
  `github.com/stencil-hq/tern-sdk/go/tern` module path — the upstream naming
  this fork renamed away from in `b49e6ab`. They say nothing about
  `github.com/Linxira-OS/TSP-sdk/go/tsp`.
- The new Go tag is `go/tsp/v0.1.0`, on the module path
  `github.com/Linxira-OS/TSP-sdk/go/tsp`.

## Next release: `0.1.1`

`0.1.1` is the next release prepared in this tree. It syncs upstream `v1.0.7`
(`e66a2e03`, 2026-12-29): `basis` accepts `"<n>ch"` and `"<n>lines"` in all
four SDKs, and slider `input` event parity lands in all four (TypeScript
matching upstream `19aadcca`/`v1.0.7`; Go names the event `InputEvent` beside
its existing `tsp.Input` session interface). The manifests are at `0.1.1`;
no tag or GitHub Release has been cut from this working tree yet.

## Versioning

`vX.Y.Z`, one version across `typescript/package.json`,
`python/pyproject.toml` and `rust/Cargo.toml`. A release tag is the plain
`vX.Y.Z` and releases every language at once; the four SDKs are versioned
together because they share one wire protocol.

The Go module is tagged separately, at its own module path, from the same
commit:

```sh
git tag -a v0.1.1        -m "TSP SDK 0.1.1"
git tag -a go/tsp/v0.1.1 -m "TSP SDK Go 0.1.1"
```

The Go module is fetched by that tag (`go get github.com/Linxira-OS/TSP-sdk/go/tsp@v0.1.1`);
the `-go` archive attached to the Release is informational, not what `go get`
reads.

Zeta consumes a released tag or commit — never `main`.

## The parity gate

A release requires all four suites to pass, and the workflow enforces it: the
`release` job `needs: [typescript, go, rust, python]`, so no asset is built
when a suite fails. The same suites, by hand:

```sh
cd typescript && bun install --frozen-lockfile && bun run typecheck && bun test
cd go/tsp     && go test ./... && go vet ./...
cd rust       && cargo test --all-targets
cd python     && PYTHONPATH=src python -m pytest -q
```

`python/tests/test_regressions.py` is POSIX-only (it reads `signal.SIGHUP`).
On Windows, run the other modules; CI covers the file on Linux.

Parity is about semantics, not syntax: a wire behavior ported to one SDK must
be ported to all four in the same change, or deferred and recorded in
[`docs/sync.md`](docs/sync.md). One standing exception is documented there:
Go's `Memo` (a renderer optimization with no wire effect). The slider `input`
event is now implemented in all four SDKs.

## What a release contains

`release.yml` runs on an annotated `v*` tag push, or on `workflow_dispatch`
with a tag name (`dry_run` defaults to `true` there). It checks the tag is
annotated and that the manifests match it, then attaches:

- `tsp-sdk-<version>-source.tar.gz` — the whole tree at the tag.
- `tsp-sdk-<version>-typescript.tar.gz`, `-python`, `-rust`, `-go`.
- `SHA256SUMS` — checksums of the archives.

Only the `release` job gets `contents: write`; the test jobs are read-only and
no registry tokens exist in the workflow. Release notes come from
`docs/release-notes/<version>.md` when present, else GitHub's generated notes.

## Owner commands for `0.1.1` (after review)

The `0.1.1` changes are in the working tree on `main`; nothing is pushed or
tagged here. Review and commit them through the usual PR path, then tag that
commit.

```sh
# 1. Review and commit the 0.1.1 changes on main (or merge them through the usual PR path).
git checkout main

# 2. Tag the release commit (both tags, same commit).
git tag -a v0.1.1        -m "TSP SDK 0.1.1"
git tag -a go/tsp/v0.1.1 -m "TSP SDK Go 0.1.1"

# 3. Push the branch and both tags. Pushing the tags is what starts the release.
git push origin main
git push origin v0.1.1 go/tsp/v0.1.1

# Dry run instead of a tag push:
#   gh workflow run release.yml -f tag=v0.1.1 -f dry_run=true
```
