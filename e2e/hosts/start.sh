#!/bin/sh
# Runs the SSH server of a host with fresh host keys.
set -eu
ssh-keygen -A >/dev/null
mkdir -p /run/sshd
set -- -D -e
# Newer servers lock out an address after failed logins, which the tests cause on purpose.
if /usr/sbin/sshd -t -o PerSourcePenalties=no 2>/dev/null; then set -- "$@" -o PerSourcePenalties=no; fi
exec /usr/sbin/sshd "$@"
