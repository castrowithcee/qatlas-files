#!/bin/sh
# Installs qfiles as the current user with the one-liner and updates it, against the fake release server.
# Usage: update.sh <folder>   with fakerelease, the programs v0.1.0, v0.1.1 and v0.1.2 and the folders trusted and foreign.
set -eu

fail() {
	printf 'update: FAIL: %s\n' "$*" >&2
	exit 1
}

# serve runs a command while both releases are served, signed with the key of the folder $1.
serve() {
	key=$1
	shift
	"$dir/fakerelease" serve "$dir/$key" "v0.1.1=$dir/v0.1.1" "v0.1.0=$dir/v0.1.0" -- "$@"
}

# serve_newer is serve with v0.1.2 on top.
serve_newer() {
	key=$1
	shift
	"$dir/fakerelease" serve "$dir/$key" "v0.1.2=$dir/v0.1.2" "v0.1.1=$dir/v0.1.1" "v0.1.0=$dir/v0.1.0" -- "$@"
}

installed() {
	got=$("$qfiles" version)
	[ "$got" = "qfiles $1" ] || fail "installed is '$got', want $1 ($2)"
}

# short_names checks that qsn and qsnip are links to the program and start its snippets.
short_names() {
	for name in qsn qsnip; do
		[ "$(readlink "$HOME/.local/bin/$name")" = qfiles ] || fail "$name is no link to qfiles ($1)"
		out=$("$HOME/.local/bin/$name" </dev/null 2>&1) && fail "$name ran without a terminal ($1)"
		case $out in *"qfiles snip needs a terminal"*) ;; *) fail "$name said: $out ($1)" ;; esac
	done
}

dir=$(cd "$1" && pwd)
qfiles=$HOME/.local/bin/qfiles
[ "$(id -u)" != 0 ] || fail "runs as root"
# shellcheck disable=SC2016 # expanded by the inner shell, which has the address of the server
one_liner='curl -fsSL "$QFILES_INSTALL_BASE_URL/download/v0.1.1/install.sh" | sh -s -- "$@"'

serve trusted sh -c "$one_liner" sh v0.1.0 || fail "the installer failed"
installed v0.1.0 "one-liner"
[ -f "$HOME/.local/share/man/man1/qfiles.1" ] || fail "the manpage is missing"
[ ! -e "$HOME/.qatlas" ] || fail "the installer wrote into the home folder"
short_names "one-liner"
# As a release from before the short names leaves it, and with a name that another program has.
rm "$HOME/.local/bin/qsn" "$HOME/.local/bin/qsnip"

out=$(serve trusted "$qfiles" update --check) || fail "update --check failed"
case $out in *"can be updated to v0.1.1"*) ;; *) fail "update --check said: $out" ;; esac
installed v0.1.0 "after update --check"

if out=$(serve foreign "$qfiles" update --yes 2>&1); then fail "update took a release signed with a foreign key"; fi
case $out in *"is not trusted"*) ;; *) fail "a foreign signature said: $out" ;; esac
installed v0.1.0 "after a foreign signature"

serve trusted "$qfiles" update --yes || fail "update failed"
installed v0.1.1 "after update"
short_names "update"
rm "$HOME/.local/bin/qsn"
echo mine >"$HOME/.local/bin/qsn"
out=$(serve trusted "$qfiles" update links 2>&1) || fail "links with a taken name failed"
case $out in *"$HOME/.local/bin/qsn stays"*) ;; *) fail "the taken name was not named: $out" ;; esac
[ "$(cat "$HOME/.local/bin/qsn")" = mine ] || fail "the file of another program changed"
rm "$HOME/.local/bin/qsn"
out=$(serve trusted "$qfiles" update --yes) || fail "the second update failed"
case $out in *"up to date"*) ;; *) fail "the second update said: $out" ;; esac

serve trusted "$qfiles" update --version v0.1.0 --yes || fail "the return to v0.1.0 failed"
installed v0.1.0 "after the return"

# v0.1.1 is left behind now: it is not offered again, a newer release is.
out=$(serve trusted "$qfiles" update --check) || fail "update --check after the return failed"
case $out in *"v0.1.1 is skipped"*) ;; *) fail "the skipped release was not named: $out" ;; esac
out=$(serve_newer trusted "$qfiles" update --check) || fail "update --check with a newer release failed"
case $out in *"can be updated to v0.1.2"*) ;; *) fail "the newer release was not offered: $out" ;; esac
installed v0.1.0 "after the checks"
