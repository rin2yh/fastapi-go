#!/usr/bin/env bash
# Rewrites the versions of the parts in the require of go.mod to the last commit of main that changed
# internal/parts. A module outside this repository gets the parts of these versions.
#   build/require.sh          the commit as of HEAD, which has to be main
#   build/require.sh REV      the commit as of REV
set -euo pipefail
cd "$(dirname "$0")/.."
if [ "$(git rev-parse --is-shallow-repository)" = true ]; then
	echo "the clone is shallow: fetch the whole history first (git fetch --unshallow)" >&2
	exit 1
fi
version=$(TZ=UTC git log -1 --first-parent --date=format-local:%Y%m%d%H%M%S --abbrev=12 --format=v0.0.0-%cd-%h "${1:-HEAD}" -- internal/parts)
if ! [[ $version =~ ^v0\.0\.0-[0-9]{14}-[0-9a-f]{12}$ ]]; then
	echo "no commit changed internal/parts: got '$version'" >&2
	exit 1
fi
sed -i -E "s#(/internal/parts/[a-z0-9]+) v[^ ]+\$#\1 $version#" go.mod
if [ "$(grep -c "/internal/parts/[a-z0-9]* $version\$" go.mod)" != 6 ]; then
	echo "go.mod does not require the six parts at $version" >&2
	exit 1
fi
echo "$version"
