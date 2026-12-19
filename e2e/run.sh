#!/bin/sh
# Scenario: drives the built qfiles at a pseudo-terminal, in sections. Meant for the CI, through `just test-e2e`.
# Usage: e2e/run.sh [section...]   none named runs every section.
# Sections with SSH hosts need Linux, Docker and the images of e2e/images.sh.
set -eu
cd "$(dirname "$0")/.."

work=$(mktemp -d "${TMPDIR:-/tmp}/qfiles-e2e.XXXXXX")
exe=
case $(uname) in MINGW* | MSYS*) work=$(cygpath -m "$work") exe=.exe ;; esac
trap 'rm -rf "$work"' EXIT
trap 'exit 1' INT TERM

# Both run inside the hosts as well, whatever their C library is.
[ "$(uname)" != Linux ] || export CGO_ENABLED=0
go build -o "$work/qfiles$exe" .
[ "$(uname)" != Linux ] || go test -c -o "$work/inside" ./e2e
# scripts/test-run bounds the time of the whole run.
QFILES_E2E_BIN="$work/qfiles$exe" QFILES_E2E_INSIDE_BIN="$work/inside" QFILES_E2E_SECTIONS="$*" go test -count=1 -timeout 0 -v -run '^TestScenario$' ./e2e
