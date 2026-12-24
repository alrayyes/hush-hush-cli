#!/usr/bin/env sh
# Tests scripts/changed-paths.sh: feeds it a changed-file list and checks
# which CI groups come out true. Run by ci.yml's `changes` job before the
# classifier is trusted to skip anything.
set -eu

cd "$(dirname "$0")/.."

fail=0

# expect <description> <true-groups, space separated> <changed files...>
expect() {
  desc="$1"
  want="$2"
  shift 2

  got="$(printf '%s\n' "$@" | sh scripts/changed-paths.sh | sed -n 's/=true$//p' | sort | tr '\n' ' ' | sed 's/ $//')"
  want="$(printf '%s\n' $want | sort | tr '\n' ' ' | sed 's/ $//')"

  if [ "$got" != "$want" ]; then
    echo "FAIL: $desc" >&2
    echo "  want: $want" >&2
    echo "  got:  $got" >&2
    fail=1
  fi
}

expect "README only runs the prose and markdown checks" "markdown prose" README.md
expect "internal/ runs the Go, Docker, packaging and nix checks, and the audit" "deps go docker_build release nix" internal/cli/cli.go
expect "a test file counts as Go, audit included" "deps go docker_build release nix" internal/cmd/get_test.go
expect "go.mod runs the Go checks and the audit" "deps go docker_build release nix" go.mod
expect "go.sum runs the audit too" "deps go docker_build release nix" go.sum
expect "Dockerfile runs the Docker checks" "docker docker_build" Dockerfile
expect "Dockerfile.release feeds the packaging build too" "docker release" Dockerfile.release
expect "goreleaser config runs the packaging checks, and biome reads it" "go markdown release" .goreleaser.yml
expect "so does its .yaml spelling" "go markdown release" .goreleaser.yaml
expect "PKGBUILD runs only the pkgbuild check" "pkgbuild" PKGBUILD
expect "lefthook.yml runs the workflow and hook checks" "actionlint markdown" lefthook.yml
expect "flake.nix runs the nix check and the packaging test" "go nix" flake.nix
expect "flake.lock runs only the nix check" "nix" flake.lock
expect "the vendorHash script runs only the nix check" "nix" scripts/update-vendor-hash.sh
expect "bun.lock runs the markdown job and the audit" "deps markdown" bun.lock
expect "package.json runs the markdown job and the audit" "deps markdown" package.json
expect "styles/ runs only the prose checks" "prose" styles/config/vocabularies/House/accept.txt
expect "the Vale image pin runs the prose checks" "prose" docker/vale/Dockerfile
expect "the ltex image pin runs the prose checks" "prose" docker/ltex/Dockerfile
expect "the Vale wrapper runs the prose checks, and is shellchecked" "actionlint prose" scripts/vale.sh
expect "the hadolint image pin runs the Docker checks" "docker" docker/hadolint/Dockerfile
expect "the golangci-lint image pin runs the Go checks" "go" docker/golangci-lint/Dockerfile
expect "the Go image pin runs the Go checks" "go" docker/golang/Dockerfile
expect "the report script runs the Go checks, whose test job runs it" "go" scripts/assemble-reports.sh
expect "the goreleaser image pin runs the packaging checks" "release" docker/goreleaser/Dockerfile
expect "the actionlint and shellcheck image pins run actionlint" "actionlint" docker/actionlint/Dockerfile
expect "the shellcheck image pin runs actionlint, which tests the wrapper" "actionlint" docker/shellcheck/Dockerfile
expect "the image wrapper runs every job that uses it" "actionlint docker go release" scripts/hook-tool.sh
expect "a workflow other than ci.yml runs actionlint" "actionlint markdown" .github/workflows/release.yml
expect "advisory-scan.yml is the scan, not the gate" "actionlint markdown" .github/workflows/advisory-scan.yml
expect "ci.yml runs everything" "actionlint deps docker docker_build go markdown nix pkgbuild prose release" .github/workflows/ci.yml
expect "the Dependabot auto-merge test runs actionlint, which runs it" "actionlint" scripts/test-dependabot-auto-merge.sh
expect "the Dependabot auto-merge workflow runs it too" "actionlint markdown" .github/workflows/dependabot-auto-merge.yml
expect "the biome config runs the format check" "markdown" biome.json
expect "an unrelated file runs nothing" "" LICENSE
expect "no changed files runs nothing" ""
expect "the dead-code allow list runs the Go jobs" "go" .deadcode-allow
expect "so does the dead-code report" "actionlint go" scripts/deadcode-report

# Every script the actionlint job shellchecks has to run that job when it
# changes, so the list in ci.yml and the group can't drift apart.
listed="$(sed -n 's/.*hook-tool\.sh shellcheck //p' .github/workflows/ci.yml | tr ' ' '\n' | grep '^scripts/' || true)"
[ -n "$listed" ] || { echo "FAIL: found no shellcheck list in ci.yml" >&2; fail=1; }
for script in $listed; do
  printf '%s\n' "$script" | sh scripts/changed-paths.sh | grep -qx 'actionlint=true' ||
    { echo "FAIL: $script is shellchecked but a change to it skips actionlint" >&2; fail=1; }
done

# The actionlint job is the one those two changes start, so it has to hold
# the test.
sed -n '/^  actionlint:/,/^  lint:/p' .github/workflows/ci.yml | grep -q 'scripts/test-dependabot-auto-merge\.sh &&' ||
  { echo "FAIL: ci.yml's actionlint job does not run test-dependabot-auto-merge.sh" >&2; fail=1; }

# An empty change list is only a real answer for a diff; the workflow
# passes --all for a push, where there is no base to diff against.
all="$(sh scripts/changed-paths.sh --all | grep -vc '=true' || true)"
[ "$all" = "0" ] || { echo "FAIL: --all left a group false" >&2; fail=1; }

exit "$fail"
