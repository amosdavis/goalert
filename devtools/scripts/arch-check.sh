#!/bin/sh

# Warn when the Go toolchain would build for a different architecture than the
# machine it runs on, which usually means a cross-compiled toolchain and binary
# output that cannot be executed locally.
#
# GOHOSTARCH is reported by the go command itself, so this needs no `uname`
# (which is absent on Windows, and absent under some minimal shells).
#
# This is deliberately a warning, not a gate: CI legitimately builds
# cross-architecture release artifacts.

GO_ARCH=$(go env GOARCH)
HOST_ARCH=$(go env GOHOSTARCH)

if [ -z "$GO_ARCH" ] || [ -z "$HOST_ARCH" ]; then
    # `go env` produced nothing (no toolchain on PATH); nothing to compare.
    exit 0
fi

if [ "$GO_ARCH" != "$HOST_ARCH" ]; then
    printf '\033[1;33mWARNING: GOARCH (%s) does not match your system architecture (%s)\033[0m\n' "$GO_ARCH" "$HOST_ARCH"
    printf '\033[1;33mThis may cause issues when building or starting the project.\033[0m\n'
    printf '\033[1;33mPlease ensure that you have the correct version of Go installed.\033[0m\n'
fi

exit 0
