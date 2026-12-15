#!/bin/sh
# Prepares a host image: the three accounts, their sudo rights and the SSH server.
set -eu

for user in e2e-password e2e-nopasswd e2e-plain; do useradd --create-home --shell /bin/bash "$user"; done
cat >/etc/sudoers.d/e2e <<'EOF'
e2e-password ALL=(ALL:ALL) ALL
e2e-nopasswd ALL=(ALL:ALL) NOPASSWD: ALL
EOF
chmod 0440 /etc/sudoers.d/e2e

mkdir -p /etc/ssh/sshd_config.d
printf 'PasswordAuthentication yes\nUsePAM yes\nUseDNS no\n' >/etc/ssh/sshd_config.d/00-e2e.conf
# A container may not set the login uid.
sed -i 's/^\(session[[:space:]]*\)required\([[:space:]]*pam_loginuid.so\)/\1optional\2/' /etc/pam.d/sshd
# Rocky Linux ships the file without any permission; the password check in a container then cannot read it.
[ "$(stat -c %a /etc/shadow)" != 0 ] || chmod 0400 /etc/shadow
