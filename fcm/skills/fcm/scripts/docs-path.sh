#!/usr/bin/env sh
# Prints the docs directory of the fcm channel version this application builds with.
# Run it from the application's root.
set -eu

dir=$(go list -m -f '{{.Dir}}' github.com/sanlilab/laravel-go-channels/fcm 2>/dev/null) || {
	echo "github.com/sanlilab/laravel-go-channels/fcm isn't in go.mod; add it with go get github.com/sanlilab/laravel-go-channels/fcm" >&2
	exit 1
}
[ -n "$dir" ] || { echo "the module isn't downloaded; run go mod download" >&2; exit 1; }
echo "$dir/docs"
