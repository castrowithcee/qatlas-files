# Qatlas Files

Qatlas Files is a file manager for the terminal that brings files, an editor and Git projects together on many
hosts, with and without sudo.

- **Hosts:** work directly on a machine or reach others over SSH, side by side.
- **Files:** browse, preview, copy and edit, also where only root may write.
- **Projects:** keep the Git repositories you work in close at hand.

You use it in the terminal interface, with mouse and keyboard alike. The program is called `qfiles`.
It is in early development.

## Installation

Qatlas Files runs on Linux, macOS and Windows, on x86-64 and ARM64. It installs for your user only and needs no
administrator rights.

On Linux and macOS, and on Windows inside WSL2:

```sh
curl -fsSL https://github.com/castrowithcee/qatlas-files/releases/latest/download/install.sh | sh
```

On Windows, in PowerShell:

```powershell
irm https://github.com/castrowithcee/qatlas-files/releases/latest/download/install.ps1 | iex
```

Windows may warn you at the first start, because the program carries no signature for Windows.

The installer checks the signature and the checksum of the release before it installs anything. For that it needs
`ssh-keygen`, which is part of OpenSSH, on Windows of the optional feature OpenSSH Client. If you prefer to read the
script first, or want a specific version, see the
[releases](https://github.com/castrowithcee/qatlas-files/releases).

To install for every user of a Linux or macOS machine, choose the folder yourself:

```sh
curl -fsSL https://github.com/castrowithcee/qatlas-files/releases/latest/download/install.sh | sudo QFILES_INSTALL_PREFIX=/usr/local sh
```

Update to the latest version at any time:

```sh
qfiles update   # with sudo, if it was installed for every user
```

## First steps

```sh
qfiles          # open the current folder
qfiles --help   # all commands
qsn             # choose and run a snippet (short for qfiles snip)
```

Pin the tabs you need every day with the command `pin tab`, which `:` finds. They open with every start.

To let your shell go to the last open folder when you quit, add one line to its configuration. For bash this is
`~/.bashrc`:

```sh
eval "$(qfiles shell-init bash)"   # or zsh; qfiles help shell covers fish and PowerShell too
```

## License

[AGPL-3.0](LICENSE)
