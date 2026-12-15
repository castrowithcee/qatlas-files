#!/bin/sh
# Builds the images of the SSH hosts, the only part of the scenario that needs the internet.
set -eu
cd "$(dirname "$0")/hosts"
for distro in ubuntu debian rocky; do
	docker build --quiet --target "$distro" --tag "qfiles-e2e-$distro" .
done
