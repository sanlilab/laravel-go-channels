#!/usr/bin/env sh
# Runs every gate in AGENTS.md (gofmt, go vet, go test) in each module.
set -eu

cd "$(dirname "$0")/.."

status=0
for mod in */go.mod; do
	dir=$(dirname "$mod")
	echo "== $dir"
	unformatted=$(gofmt -l "$dir")
	if [ -n "$unformatted" ]; then
		echo "gofmt: these files need formatting:" >&2
		echo "$unformatted" >&2
		status=1
	fi
	(cd "$dir" && go vet ./... && go test ./...) || status=1
done

exit $status
