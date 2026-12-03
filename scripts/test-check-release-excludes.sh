#!/usr/bin/env sh
set -eu

# Cases for scripts/check-release-excludes.sh. Each builds a fixture tree with a
# README.md, a LICENSE and a docs/ directory, and the given exclude-paths.

here=$(cd "$(dirname "$0")" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
fail=0
n=0

# case_ <name> <pass|fail> <exclude-paths JSON array>
case_() {
	n=$((n + 1))
	mkdir -p "$work/$n/docs"
	touch "$work/$n/README.md" "$work/$n/LICENSE"
	printf '{"packages":{".":{"exclude-paths":%s}}}\n' "$3" >"$work/$n/release-please-config.json"
	if sh "$here/check-release-excludes.sh" "$work/$n" >/dev/null 2>&1; then got=pass; else got=fail; fi
	if [ "$got" = "$2" ]; then
		echo "ok   $1"
	else
		echo "FAIL $1: expected $2, got $got"
		fail=1
	fi
}

case_ "a directory" pass '["docs"]'
case_ "no entries" pass '[]'
case_ "a file" fail '["docs","README.md"]'
case_ "a file with no extension" fail '["LICENSE"]'
case_ "a path that isn't there" fail '["gone"]'
case_ "one slash either side" pass '["/docs/"]'
case_ "a leading ./" fail '["./docs"]'
case_ "the root, which skips every commit" fail '["."]'
case_ "a parent segment" fail '["docs/../docs"]'
case_ "an empty segment" fail '["docs//"]'
case_ "an empty entry" fail '[""]'

n=$((n + 1))
mkdir -p "$work/$n"
printf '{"exclude-paths":["README.md"],"packages":{".":{}}}\n' >"$work/$n/release-please-config.json"
touch "$work/$n/README.md"
if sh "$here/check-release-excludes.sh" "$work/$n" >/dev/null 2>&1; then
	echo "FAIL a file in the top-level list: expected fail, got pass"
	fail=1
else
	echo "ok   a file in the top-level list"
fi

n=$((n + 1))
mkdir -p "$work/$n"
echo 'not json' >"$work/$n/release-please-config.json"
if sh "$here/check-release-excludes.sh" "$work/$n" >/dev/null 2>&1; then
	echo "FAIL an unreadable config: expected fail, got pass"
	fail=1
else
	echo "ok   an unreadable config"
fi

# The repository's own config.
if sh "$here/check-release-excludes.sh" >/dev/null; then
	echo "ok   this repository"
else
	echo "FAIL this repository"
	fail=1
fi

exit "$fail"
