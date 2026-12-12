#!/bin/bash
set -euxo pipefail

SCRIPT_DIR="${SCRIPT_DIR:-$( cd "$( dirname "${BASH_SOURCE[0]}" )" >/dev/null 2>&1 && pwd )}"
ROOT_DIR="$SCRIPT_DIR"

BINDINGS_DIR="$ROOT_DIR/binding_tests"
BINARIES_DIR="$ROOT_DIR/target/debug"

if [[ "$OSTYPE" == "darwin"* ]]; then
LIB_FILE="$BINARIES_DIR/libuniffi_fixtures.dylib"
else
LIB_FILE="$BINARIES_DIR/libuniffi_fixtures.so"
fi

if [ -n "${1:-}" ]; then
	if [ -f "$BINDINGS_DIR/${1}" ]; then
		SELECT="$BINDINGS_DIR/${1}"
	else
		SELECT="-run ${1}"
	fi
else
	SELECT=""
fi

# The bindings call the library through purego, so they need no cgo.
pushd $BINDINGS_DIR
UNIFFI_FIXTURES_LIB="$LIB_FILE" \
	CGO_ENABLED="${CGO_ENABLED:-0}" \
	go test -v $SELECT
