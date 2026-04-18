#!/bin/sh
set -eu

if [ ! -d "./student" ]; then
	echo "error: missing student directory" >&2
	exit 1
fi

exec ./student/script.sh
