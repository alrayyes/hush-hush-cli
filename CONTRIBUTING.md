# Contributing

This file is for whoever changes this codebase. The [README](README.md) is
for whoever runs it.

## Getting set up

- **Go**, the version in `go.mod` or newer
  — for editor/IDE tooling (`gopls`, `go build`/`go test`
  run by hand) and the container-integration test, which needs a real Go
  toolchain outside the hooks. Not required for the hooks themselves; see
  below.
- **[Docker](https://docs.docker.com/get-docker/)**, running. Every Go hook
  command (`golangci-lint fmt`/`run`, `go mod edit -fmt`/`tidy -diff`,
  `go test`, `actionlint`) runs through the `golang`/`golangci-lint` image
  that `go.mod`'s own `go` directive and CI both match, not whatever Go/
  golangci-lint happen to be on your `PATH` — a host toolchain drifting
  from the pinned image independently (a package manager updating one
  without the other) is a real failure mode this closes, not a
  hypothetical one.
- **Docker, for the prose checks and the linters.** The style and grammar
  checks run from `scripts/lint-vale.sh` and `scripts/lint-ltex.sh`, and
  `scripts/hook-tool.sh` runs `go`, `golangci-lint`, `hadolint`, `goreleaser`,
  `actionlint` and the secret scan. Each runs from the image pinned in
  `docker/<tool>/Dockerfile`, which Dependabot bumps and CI uses too, so with
  Docker running you need nothing else.
- **[bun](https://bun.sh)** for the tooling that isn't Go — commitlint,
  Biome, markdownlint, and the [lefthook](https://lefthook.dev) that runs
  the git hooks. There's a `package.json`, but nothing here is JavaScript; it
  exists only so those tools resolve and stay pinned.
- **[`jq`](https://jqlang.org)**, which the pre-push check of the release
  configuration reads JSON with.

One command installs the linters and the git hooks:

```sh
bun install
```

The `prepare` script runs `lefthook install` for you — an uninstalled hook
silently does nothing, which is worse than not having one.

## Everyday commands

The hooks and CI both run these through the pinned Docker image; running
them bare against your own `go`/`golangci-lint` is fine for quick
iteration, but only the Docker-wrapped form is the actual gate.

```sh
go build ./...
go vet ./...
go test ./...
go test -tags=integration ./integration/...  # needs Docker, boots the real hush-hush server
golangci-lint run
golangci-lint fmt          # the fixer; `run` stays the check

bun run format:check       # biome format, add --write to fix
bun run lint:md
./scripts/lint-vale.sh     # house style; only error-level alerts fail
./scripts/lint-ltex.sh     # grammar
./scripts/check-image-pins.sh  # one image, one version, in every file that pins it
```

CI's `test` job runs the tests twice: once with `-race`, once for coverage.
They're apart on purpose. Atomic coverage counters look like synchronization to
the [race detector](https://go.dev/doc/articles/race_detector), so one run doing
both misses real races.

## Which checks run

CI and the `pre-push` hook run a check only when the files it covers
change, so a README-only pull request skips the Go, Docker, Nix and
packaging jobs. The file globs live in `scripts/changed-paths.sh` for CI
and in `lefthook.yml` for the hook; a new job needs a group in the first,
a case in `scripts/changed-paths.test.sh` and a matching glob in the
second. `commits`, `secrets` and `check` always run.

Both hooks scan for secrets (`scripts/scan-secrets.sh`):
`pre-commit` reads the staged changes, `pre-push` the commits the upstream
doesn't have yet, or the remote's default branch doesn't for a new branch.

The `pre-commit` hook judges only what the commit contains. Every job gets the
staged file list (or reads the staged Dockerfile from the index), so a
half-finished file elsewhere in the tree can't fail, rewrite, or join your
commit. Checks that need the whole tree, a build or the network (`actionlint`,
`docker build`, the whole-set `vale` run) live in `pre-push` and CI.
`./scripts/lint-vale.sh` takes optional file arguments: with them, it lints only
those; with none, it syncs the styles and lints the whole set.
`.vale.ini` pins each Vale package to a release URL, so bump them by hand; the
full run fails on an unpinned one.

## Dependency advisories

Two jobs share the work, both through
[advisory-scan](https://github.com/alrayyes/advisory-scan). The `audit` job runs
`govulncheck` and `bun audit` on the pull request and on its base, and fails
only on advisories the pull request adds, so one published overnight doesn't
turn unrelated pull requests red. It runs when a `.go` file, `go.mod`, `go.sum`,
`package.json` or `bun.lock` change. `advisory-scan.yml` audits `main` daily, on
every push that changes the manifests or lock files and on demand, and keeps
one open issue titled "Dependency advisories". It closes that issue when the
audit is clean.
There is no ignore list: an advisory with no fix stays in that issue until one
ships.

No pre-push hook runs the audit: it would fail every push the day an
advisory lands on `main`, whatever the push changed. To check by hand, run
`bun audit` and `go run golang.org/x/vuln/cmd/govulncheck@v1.8.0 ./...`.

## Where this came from

`hush-hush-cli` split out of [`hush-hush`](https://github.com/alrayyes/hush-hush),
which still owns the server and the secrets-object-store design this client
talks to. See [`openspec/changes/archive/2026-09-03-split-cli-into-own-repo/`](openspec/changes/archive/2026-09-03-split-cli-into-own-repo/)
for why the split happened. The split is done: the code
(`cmd/hush-hush-cli`, `internal/cmd`, `internal/render`, `internal/cli`,
`internal/client`, `internal/seal`, `internal/cliconfig`) lives only here now,
`hush-hush` has removed its own copy, and every packaging path (AUR,
`.deb`/`.rpm`, Docker, `go install`) ships from this repo's own release
pipeline, and so does the Nix flake - see [INSTALL.md](INSTALL.md).

## Dead code

[`deadcode`](https://pkg.go.dev/golang.org/x/tools/cmd/deadcode) reports
functions no `main` can reach, including exported ones. Tests don't count as
callers. It's pinned as a tool in `go.mod` and is report-only: CI runs
`scripts/deadcode-report`, which prints what's new and passes either way. It
runs once for each of `linux`, `darwin` and `windows`, and reports a function
only if it's dead in all of them.

```sh
./scripts/hook-tool.sh go sh scripts/deadcode-report        # what's new, report-only
./scripts/hook-tool.sh go sh scripts/test-deadcode-report   # the report's own cases
```

`.deadcode-allow` lists the findings to keep quiet about, one `<package>
<function>` per line. Rewrite it with `./scripts/hook-tool.sh go sh
scripts/deadcode-report --list`, redirected into the file.

## Commit messages

[Conventional Commits](https://www.conventionalcommits.org/):
`type(scope): description`, types `feat`/`fix`/`docs`/`style`/`refactor`/
`perf`/`test`/`build`/`ci`/`chore`/`revert`. Subject under 50 characters,
lowercase, no trailing full stop. commitlint enforces the shape at
commit-msg and again in CI.
Dependabot can't wrap its commit bodies, so CI lints only the subject of its
commits (`scripts/lint-commits.sh`).

## Branching, review, and release

Every change goes through a pull request — nothing is pushed straight to
`main`. The one unavoidable exception is the commit that bootstrapped this
repo: there's no branch to open a pull request against before the first
commit exists.

The pull request **title** has to be a valid Conventional Commit too —
`pr-title.yml` checks it, since a squash merge defaults the squash commit's
message to the pull request title and commitlint only ever reads commit
objects.

[release-please](https://github.com/googleapis/release-please) reads the
Conventional Commits on `main` and keeps a release pull request open with
the next version and changelog entry; merging that one tags the release.
[goreleaser](https://goreleaser.com) then builds the binaries and packages
onto the release release-please just cut. Nobody picks a version by hand.

Only logic changes should release. release-please skips a commit that only
touches a directory in `exclude-paths` (`release-please-config.json`): CI,
scripts, tool pins, specs and test-only packages. It matches directory
prefixes only, so it can't skip a single file, and
`scripts/check-release-excludes.sh` fails if one is listed. For a root
file such as `README.md`, `lefthook.yml` or a lock file, and for
`*_test.go`, the commit type decides, so without a check a `fix:` that touches only
`README.md` would release. `scripts/check-release-type.sh` rejects a
`feat:`, `fix:` or `perf:` that changes nothing that ships, in the
`commit-msg` hook, on every commit in CI, and on the pull request title. Use
`docs:`, `test:`, `ci:`, `build:` or `chore:` there. The hook sees only what's
staged, so to amend a `fix:` with docs alone, commit with `--fixup` instead.
