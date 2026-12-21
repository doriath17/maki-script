#!/bin/sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(CDPATH= cd -- "$script_dir/.." && pwd)
cd "$repo_root"

tmpdir=
cleanup() {
	if [ -n "$tmpdir" ]; then
		rm -rf "$tmpdir"
	fi
}
trap cleanup 0
trap 'exit 1' HUP INT TERM

tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/maki-check.XXXXXX")

unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	printf '%s\n' "$unformatted" >&2
	exit 1
fi

go vet ./...
go test ./...
go build -o "$tmpdir/maki" ./cmd/maki
