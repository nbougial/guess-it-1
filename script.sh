#!/bin/sh
set -eu

SCRIPT_DIR=$(
	CDPATH= cd -- "$(dirname -- "$0")"
	pwd
)
STUDENT_DIR="$SCRIPT_DIR/student"
BIN="$STUDENT_DIR/guess-it"

if [ ! -d "$STUDENT_DIR" ]; then
	echo "error: missing student directory" >&2
	exit 1
fi

if ! command -v go >/dev/null 2>&1; then
	echo "error: go command not found" >&2
	exit 1
fi

if [ ! -x "$BIN" ] || find "$STUDENT_DIR" -type f \( -name '*.go' -o -name 'go.mod' \) -newer "$BIN" | grep -q .; then
	(
		cd "$STUDENT_DIR"
		go build -o guess-it .
	)
fi

exec "$BIN"
