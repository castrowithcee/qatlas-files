---
title: Git accounts
order: 5
keywords: [git account, token, GitHub, GitLab, Gitea, Forgejo, Codeberg, API, scope, certificate]
screens: [vault/need, vault/account, vault/token, vault/asking, vault/wide, vault/accounts, vault/forget]
---
# What they are for

An account lets qfiles ask a Git host such as GitHub for your repositories, which `clone repository` then lists. The host knows you by a token, which you create on its web pages. The token is in the vault of this device alone. It goes to the address of its account and nowhere else, never to a server you work on.

# Add an account

The command `add git account` starts it. Where there is no vault, qfiles first offers to create one: {confirm} goes on, {back} leaves. A locked vault asks for its passphrase.

- `Git host` is the kind: GitHub, GitLab, Codeberg, Forgejo or Gitea. For GitHub, GitLab.com and Codeberg the address is filled in. For a server of your own, type its address, with a folder where it has one.
- The address needs `https`. `http` works only for this device itself.
- The name is yours to choose, and each is used once.
- qfiles then asks for the token, hidden. It asks the Git host who the token belongs to, and {back} stops that. After a token the host does not accept, it asks again. Where the address or the certificate is the problem, the form comes back.

# Least rights

qfiles only reads. Create a token that can do no more:

- **GitHub:** a fine-grained token for your repositories with the permission `Metadata: read`. A classic token cannot read private repositories without being allowed to write as well.
- **GitLab:** the scope `read_api`.
- **Codeberg, Forgejo and Gitea:** `read:user` and `read:repository`.

Where the Git host tells that a token may do more, qfiles names those rights and asks whether to keep it: {confirm} keeps it, {back} drops it. Not every host tells: GitHub says nothing about fine-grained tokens, and Forgejo and older versions of Gitea only show that a token may read notifications.

# Look after accounts

- `check git account` asks the Git host whether the token still works and whose it is.
- `renew git token` puts another token in place of the old one, such as after it has expired.
- `remove git account` removes the account and its token from this device after a question: {confirm} removes them, {back} keeps them. Revoke the token at the Git host as well.

Each of them shows your accounts as a list. Type to filter it, {enter} takes the marked one and {back} closes the list. The area Vault lists the tokens beside your SSH keys, never their content.

# When it does not work

- **The certificate is not trusted:** a server of your own may have a certificate that this device does not know. Add its authority to the certificates of the system.
- **No such Git host at this address:** the address or the kind of Git host is wrong, or the server sends to another address. qfiles never follows there with a token.
