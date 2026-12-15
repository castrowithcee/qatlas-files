---
title: Vault
order: 3
keywords: [vault, passphrase, recovery key, encrypted, lock]
screens: [vault]
---
# What it is for

The vault keeps SSH keys and unsaved changes to protected files encrypted on this device. It is voluntary: without one, qfiles works and never asks for it. It never holds passwords, and it is never copied to a host.

# Open and lock

- {vault} opens the page of the vault, and {vault.create} creates it there.
- qfiles asks for the passphrase only when something needs the vault. {lock} opens or locks it at any time.
- The vault locks by itself after some minutes without use, which the settings change, and when qfiles ends.
- While it is locked, new entries wait encrypted and join the others once it opens.

# Passphrase and recovery key

Either of them opens the vault, and nothing else does, not even sudo. If you lose both, the content is lost.

- qfiles shows the recovery key once. Keep it away from this device.
- {vault.passphrase} sets a new passphrase with the old one or with the recovery key.
- {vault.recovery} replaces the recovery key while the vault is open.
