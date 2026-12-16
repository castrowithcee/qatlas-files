#!/bin/sh
# Builds the images of the SSH hosts, the only part of the scenario that needs the internet.
set -eu
cd "$(dirname "$0")/hosts"
log=$(mktemp)
trap 'rm -f "$log"' EXIT

# A mirror of packages can be away for a moment, so a failed build runs again.
build() {
	for pause in 15 45 0; do
		if docker build --progress plain --target "$1" --tag "qfiles-e2e-$1" . >"$log" 2>&1; then
			return
		fi
		echo "building the image for $1 failed:" >&2
		tail -n 60 "$log" >&2
		sleep "$pause"
	done
	return 1
}

for distro in ubuntu debian rocky; do
	build "$distro"
done
