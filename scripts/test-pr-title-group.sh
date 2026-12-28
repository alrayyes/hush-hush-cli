#!/usr/bin/env sh
# A late `edited` event carries the old head. Unless the concurrency group
# names the head, it cancels the new head's run and the required check never
# reports.
set -eu

workflow="$(dirname "$0")/../.github/workflows/pr-title.yml"

grep -E '^  group:' "$workflow" | grep -qF 'github.event.pull_request.head.sha' || {
	echo "$workflow: the concurrency group doesn't name the pull request's head" >&2
	exit 1
}
