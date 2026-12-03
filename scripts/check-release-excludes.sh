#!/usr/bin/env sh
set -eu

# Fails when release-please-config.json excludes anything but a directory.
# release-please matches an entry as a directory prefix only
# (src/util/commit-exclude.ts), so a file listed there excludes nothing and a
# commit touching it still releases.
#
# Takes the repository root as an optional argument, for the test's fixtures.

cd "${1:-$(dirname "$0")/..}"

entries=$(jq -r '[."exclude-paths", .packages[]?."exclude-paths"] | map(. // []) | add | .[]' release-please-config.json)

fail=0
while IFS= read -r entry; do
	[ -n "$entry" ] || continue
	[ -d "$entry" ] || {
		echo "error: release-please-config.json excludes '$entry', which isn't a directory: it excludes nothing" >&2
		fail=1
	}
done <<LIST
$entries
LIST

exit "$fail"
