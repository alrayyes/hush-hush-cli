#!/bin/sh
# Tests scripts/scan-secrets.sh, the local hooks' secret scan, against a
# throwaway repository, and that lefthook.yml calls it.
set -eu

# A hook exports GIT_DIR, which would point every git call below at this repo.
# shellcheck disable=SC2046 # one variable name per word
unset $(git rev-parse --local-env-vars)
export GIT_CONFIG_GLOBAL=/dev/null GIT_AUTHOR_NAME=test GIT_COMMITTER_NAME=test
export GIT_AUTHOR_EMAIL=test@example.invalid GIT_COMMITTER_EMAIL=test@example.invalid

root=$(cd "$(dirname "$0")/.." && pwd -P)
repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
fail=0

# Built here so this file holds nothing a scanner would flag.
secret="token = ghp_$(head -c 4096 /dev/urandom | LC_ALL=C tr -dc 'A-Za-z0-9' | head -c 36)"

g() { git -C "$repo" "$@"; }
commit() {
	echo "$1" >"$repo/$2"
	g add "$2"
	g commit -q -m "$2"
}

# expect <description> <pass|fail> <staged|outgoing>
expect() {
	if (cd "$repo" && sh "$root/scripts/scan-secrets.sh" "$3") >"$repo/.git/scan.log" 2>&1; then
		got=pass
	else
		got=fail
	fi
	if [ "$got" != "$2" ]; then
		echo "FAIL: $1: want $2, got $got" >&2
		cat "$repo/.git/scan.log" >&2
		fail=1
	fi
}

g init -q -b main
# hook-tool.sh reads the image pin from the repository it scans.
mkdir -p "$repo/docker/gitleaks"
cp "$root/docker/gitleaks/Dockerfile" "$repo/docker/gitleaks/"
commit base base

echo harmless >"$repo/clean"
g add clean
expect "a clean staged file" pass staged
echo "$secret" >"$repo/leak"
g add leak
expect "a staged secret" fail staged
g rm -q -f --cached leak clean
rm "$repo/leak" "$repo/clean"

# A branch with no upstream is compared with the remote's default branch.
g update-ref refs/remotes/origin/main HEAD
g checkout -q -b topic
commit harmless one
expect "clean outgoing commits, no upstream" pass outgoing
commit "$secret" leak
g rm -q leak
g commit -q -m 'remove it again'
expect "an outgoing secret, no upstream" fail outgoing

g update-ref refs/remotes/origin/topic HEAD
g config remote.origin.url "$repo/nowhere"
g config remote.origin.fetch '+refs/heads/*:refs/remotes/origin/*'
g branch -q --set-upstream-to=origin/topic
expect "a secret the upstream already has" pass outgoing
commit "$secret" leak2
expect "an outgoing secret, with an upstream" fail outgoing

# With nothing to compare against, the whole history is outgoing.
g branch -q --unset-upstream
g update-ref -d refs/remotes/origin/main
g update-ref -d refs/remotes/origin/topic
expect "a secret, with no remote branch at all" fail outgoing

for mode in staged outgoing; do
	grep -q "run: ./scripts/scan-secrets.sh $mode\$" "$root/lefthook.yml" || {
		echo "FAIL: no lefthook.yml job runs scan-secrets.sh $mode" >&2
		fail=1
	}
done

exit "$fail"
