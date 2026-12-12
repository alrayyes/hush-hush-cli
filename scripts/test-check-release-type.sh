#!/usr/bin/env sh
# Cases for scripts/check-release-type.sh: whether a commit type is allowed for
# a given list of changed paths.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
fail=0

# check <pass|fail> <subject> <paths...>
check() {
	expected=$1
	subject=$2
	shift 2
	if printf '%s\n' "$subject" | sh "$here/check-release-type.sh" "$@" >/dev/null 2>&1; then
		got=pass
	else
		got=fail
	fi
	if [ "$got" != "$expected" ]; then
		echo "FAIL: '$subject' on $*: expected $expected, got $got" >&2
		fail=1
	fi
}

check fail "fix: typo" README.md
check fail "feat: add job" .github/workflows/ci.yml
check fail "perf: faster" internal/cli/root_test.go
check fail "fix: fixture" internal/cli/testdata/config.toml
check fail "fix: fake" internal/testserver/server.go
check fail "fix: real server" integration/container_test.go
check fail "feat!: rewrite" CONTRIBUTING.md
check fail "fix(hooks): order" lefthook.yml scripts/scan-secrets.sh
check fail "fix(deps): override" package.json bun.lock
check pass "fix: nil check" internal/cli/root.go
check pass "feat(cli): flag" cmd/hush-hush-cli/main.go
check pass "fix(deps): bump cobra" go.mod go.sum
check pass "fix(docker): base image" Dockerfile
check pass "fix(docker): base image" Dockerfile.release
check pass "fix: archive name" .goreleaser.yml
check pass "fix(nix): update flake.lock" flake.lock
check pass "fix(nix): man pages" flake.nix
check pass "fix(aur): depends" PKGBUILD
check pass "feat: flag" README.md internal/cli/root.go
check pass "docs: typo" README.md
check pass "chore(main): release 1.2.3" CHANGELOG.md .release-please-manifest.json
check pass "test: cover" internal/cli/root_test.go
check pass "Merge branch 'main' into x" README.md
check pass "fix: empty"

exit "$fail"
