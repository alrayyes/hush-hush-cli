#!/usr/bin/env sh
# Works out which CI check groups a change touches (rules/ci.md: run a
# check only when the files it covers change). Reads changed file names on
# stdin, one per line, and prints `<group>=true|false` for each group, the
# format $GITHUB_OUTPUT takes. `--all` skips stdin and marks every group
# true, for a push to main where there is no base to diff against.
#
# Each group lists the files it covers, the tool's own config and
# lockfile, and ci.yml itself, so editing the pipeline runs everything.
# Always-on jobs (commits, secrets, pr-title) don't appear here. When you
# add a job to ci.yml, give it a group here and a case in
# changed-paths.test.sh, and mirror the glob in lefthook.yml.
set -eu

# Every group also fires on a change to the pipeline itself.
PIPELINE='^\.github/workflows/ci\.yml$|^scripts/changed-paths(\.test)?\.sh$'

# The wrapper every image-backed job runs its tool through, and its test.
HOOK='^scripts/(test-)?hook-tool\.sh$'

# The other scripts the actionlint job shellchecks. changed-paths.test.sh fails
# when ci.yml lists one this misses.
LINTED='^scripts/(vale|lint-vale|lint-ltex|(test-)?lint-commits|(test-)?check-image-pins|(test-)?check-release-excludes|test-secret-scan|(test-)?scan-secrets|test-dependabot-auto-merge|test-coverage-report|test-race-step|test-pr-title-group|(test-)?check-release-type)\.sh$'

# Go source, module files, linter config, and anything the Go jobs read.
GO='\.go$|^go\.(mod|sum)$|^\.golangci\.yml$'

changed="$(mktemp)"
trap 'rm -f "$changed"' EXIT

if [ "${1:-}" = "--all" ]; then
  echo .github/workflows/ci.yml >"$changed"
else
  cat >"$changed"
fi

# group <name> <extended regex>: true when any changed file matches it or
# the pipeline pattern.
group() {
  if grep -Eq -e "$2" -e "$PIPELINE" "$changed"; then
    echo "$1=true"
  else
    echo "$1=false"
  fi
}

# The test job also runs the script that assembles its reports, and
# internal/cmd/man_packaging_test.go reads .goreleaser.yml.
group go "$GO|^\\.deadcode-allow$|^scripts/(test-)?deadcode-report$|^flake\\.nix$|^docker/(golang|golangci-lint)/|^scripts/(assemble-reports\\.sh|tests-index\\.py)$|^\\.goreleaser\\.ya?ml$|$HOOK"
# The audit gate (advisory-scan) reads the manifests and the lockfiles, and
# govulncheck reports only vulnerable code the build calls, so a Go-only change
# can introduce a finding too.
group deps "^(go\.(mod|sum)|package\.json|bun\.lock)$|\.go$"
group actionlint "^lefthook\\.yml$|^\\.github/workflows/|^docker/(actionlint|shellcheck)/|$HOOK|$LINTED|^scripts/(test-)?deadcode-report$"
group docker "^(Dockerfile|Dockerfile\\.release|\\.dockerignore|\\.hadolint\\.yaml)$|^docker/hadolint/|$HOOK"
# The from-source Dockerfile copies the whole tree, so Go changes can break it.
group docker_build "^(Dockerfile|\.dockerignore)$|$GO"
# goreleaser builds the binary, the man pages and the Docker image.
group release "^(\\.goreleaser\\.ya?ml|Dockerfile\\.release)$|^manpages/|^docker/goreleaser/|$HOOK|$GO"
group pkgbuild '^(PKGBUILD|\.SRCINFO)$|\.install$'
# The flake builds from source, so Go changes can stale its vendorHash.
group nix "^flake\.(nix|lock)$|^scripts/update-vendor-hash(\.test)?\.sh$|$GO"
# biome covers every md/yml/yaml file; bun's own files and the
# markdown/biome config round it out.
group markdown '\.(md|ya?ml)$|^(package\.json|bun\.lock|biome\.json|\.biomeignore|\.markdownlint-cli2\.yaml|\.editorconfig)$'
group prose '\.md$|^styles/|^\.vale\.ini$|^\.ltex\.json$|^scripts/(lint-(vale|ltex)|vale)\.sh$|^docker/(vale|ltex)/'
