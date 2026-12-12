#!/bin/sh
# The local hooks' secret scan, from the pinned gitleaks image
# (rules/secrets.md). CI's gitleaks.yml reads the whole history; these catch a
# secret before it gets that far. Usage: scan-secrets.sh <staged|outgoing>
set -eu

scan() {
	"$(dirname "$0")/hook-tool.sh" gitleaks git --redact --no-banner "$@" .
}

case ${1:-} in
staged) scan --staged ;;
outgoing)
	# A new branch has no upstream, so it is compared with the remote's default
	# branch, and with neither there is nothing to leave out.
	if base=$(git rev-parse -q --verify '@{upstream}' 2>/dev/null) ||
		base=$(git rev-parse -q --verify refs/remotes/origin/HEAD) ||
		base=$(git rev-parse -q --verify refs/remotes/origin/main); then
		range=$base..HEAD
	else
		range=HEAD
	fi
	scan --log-opts="$range --diff-merges=remerge"
	;;
*)
	echo "usage: scan-secrets.sh <staged|outgoing>" >&2
	exit 2
	;;
esac
