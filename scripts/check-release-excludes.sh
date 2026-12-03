#!/usr/bin/env sh
set -eu

# Fails when release-please-config.json excludes anything but a directory.
# release-please matches an entry as a directory prefix only
# (src/util/commit-exclude.ts), so a file listed there excludes nothing and a
# commit touching it still releases.
#
# Takes the repository root as an optional argument, for the test's fixtures.

cd "${1:-$(dirname "$0")/..}"

# Each entry is prefixed with "=", so an empty one is still a line.
entries=$(jq -r '[."exclude-paths", .packages[]?."exclude-paths"] | map(. // []) | add | .[] | "=" + .' release-please-config.json)

fail=0
while IFS= read -r line; do
	[ -n "$line" ] || continue
	entry=${line#=}
	# release-please strips one slash from each end and compares the rest as
	# written, and reads "." as the root.
	path=${entry#/}
	path=${path%/}
	case "/$path/" in
	*//* | */./* | */../*) ;;
	*) [ -d "$path" ] && continue ;;
	esac
	echo "error: release-please-config.json excludes '$entry', which isn't a directory release-please can match" >&2
	fail=1
done <<LIST
$entries
LIST

exit "$fail"
