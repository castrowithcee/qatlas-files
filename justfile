# Test entry points; every recipe runs through scripts/test-run, which applies the host test budget.
set positional-arguments

run := "scripts/test-run"

# Formatting, vet and the Go tests; stops at the first failure. Optional package filter.
test-fast *args:
    @if [ $# -eq 0 ]; then set -- ./...; fi; {{run}} sh -ec 'f=$(gofmt -l .); [ -z "$f" ] || { echo "gofmt: $f" >&2; exit 1; }; go vet "$@"; go test -count=1 -failfast "$@"' sh "$@"

# Formatting, vet, build and all Go tests. Optional test name filter.
test filter="":
    @{{run}} sh -ec 'f=$(gofmt -l .); [ -z "$f" ] || { echo "gofmt: $f" >&2; exit 1; }; go build ./...; go vet ./...; if [ -n "$1" ]; then go test -count=1 -run "$1" ./...; else go test -count=1 ./...; fi' sh "{{filter}}"

# Every test function that differs from the base, five times each, for the CI; one failed run fails.
test-repeat base:
    @{{run}} scripts/test-repeat "$1" 5

# Scenario at a pseudo-terminal and against SSH hosts in containers, for the CI. Optional section names.
test-e2e *sections:
    @env TEST_KIND=e2e {{run}} e2e/run.sh "$@"

# Images of the SSH hosts for test-e2e; needs the internet.
e2e-images:
    @e2e/images.sh

# Lowers the frozen size list to the current values and drops resolved entries.
size-update:
    @{{run}} go test -count=1 -run '^TestSizeLimits$' . -update

# Writes the golden screens again; check the diff afterwards.
snap-update:
    @SNAP_UPDATE=1 {{run}} go test -count=1 -run Golden ./internal/tui/...

# Writes the objects that put windows.manifest into qfiles.exe.
manifest-update:
    @{{run}} go test -count=1 -run '^TestManifest$' . -update
