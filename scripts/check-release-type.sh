#!/usr/bin/env sh
# Reads a commit message or pull request title on stdin (only its first line
# matters) and takes the changed paths as arguments. Fails a feat:, fix: or
# perf: that touches nothing that ships: release-please releases on the type,
# and exclude-paths only skips whole directories (rules/releases.md).
set -eu

IFS= read -r subject || true

case $subject in
feat | feat[!a-z]* | fix | fix[!a-z]* | perf | perf[!a-z]*) ;;
*) exit 0 ;;
esac

[ "$#" -gt 0 ] || exit 0

for path in "$@"; do
	case $path in
	# Test-only: not in the binary or any package.
	*_test.go | */testdata/* | internal/testserver/*) continue ;;
	cmd/* | internal/* | go.mod | go.sum | Dockerfile | Dockerfile.release | .goreleaser.yml | flake.nix | flake.lock | PKGBUILD) exit 0 ;;
	esac
done

type=${subject%%[!a-z]*}
echo "error: '$type:' cuts a release, but nothing changed here ships (cmd/, internal/, go.mod, go.sum, the Dockerfiles, .goreleaser.yml, the flake, PKGBUILD)." >&2
echo "       Use docs:, test:, ci:, build: or chore: instead." >&2
exit 1
