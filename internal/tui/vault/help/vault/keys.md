---
title: SSH keys in the vault
order: 4
keywords: [SSH key, import, new key, public key, hosts, authorized_keys, agent]
screens: [vault/newkey, vault/import, vault/keysecret, vault/public, vault/hosts]
---
# SSH keys

A key in the vault logs in to hosts without ever being a file on this device. The keys in ~/.ssh and in your ssh-agent go on working beside it.

- A host you forward your agent to never sees the keys of the vault, only your own agent.

# The forms

- {new} asks for a name and the hosts of the new key in a form, and {save} makes an Ed25519 key in the vault. Where there is no vault, it creates the vault first.
- {vault.import} asks for the file of a private key on this device, `~/.ssh/` is typed in, and for the hosts. {save} takes the key into the vault and the file stays. A key with a passphrase asks for it hidden, and again after a wrong one. A file that is no usable key, a key the vault has already, a missing file and a file you may not read each give a message.
- Hosts are names as in `ssh <name>`, parted by spaces. A key without hosts is offered to every host, but only while the vault is open. qfiles then asks for the passphrase of the vault once such a host takes the key.
- {vault.hosts} opens the same field for the marked key, and {save} sets the hosts.
- A new or imported key is followed by a notice with its public half, which is on the clipboard too. {info} shows it again. Put that line into `~/.ssh/authorized_keys` on the host, and {back} closes the notice.
