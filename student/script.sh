#!/bin/sh
set -eu

SCRIPT_DIR=$(
	CDPATH= cd -- "$(dirname -- "$0")"
	pwd
)
BIN="$SCRIPT_DIR/guess-it"

if ! command -v go >/dev/null 2>&1; then
	echo "error: go command not found" >&2
	exit 1
fi

if [ ! -x "$BIN" ] || find "$SCRIPT_DIR" -type f \( -name '*.go' -o -name 'go.mod' \) -newer "$BIN" | grep -q .; then
	(
		cd "$SCRIPT_DIR"
		go build -o guess-it .
	)
fi

exec "$BIN"
