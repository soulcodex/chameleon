---
title: Installation
description: Install Chameleon on Linux or macOS with Homebrew or the versioned shell installer.
---

Chameleon runs on Linux and macOS, on both x86-64 and ARM64. Choose Homebrew or
the shell installer. The CLI is a self-contained binary.

## Homebrew

```sh
brew install soulcodex/tap/chameleon
```

Homebrew manages the binary and its updates:

```sh
brew upgrade chameleon
```

## Shell installer

Download the installer from a release tag. The URL pins the installer source to
that version rather than following changes on a branch.

```sh
curl --fail --show-error --location \
  https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/install.sh \
  --output install.sh
```

Review the downloaded script, then run it:

```sh
bash install.sh
```

The installer supports Linux and macOS. It installs to a user-owned location,
verifies the downloaded binary's checksum and preserves your harness and agent
tool configuration. It refuses to replace an unmanaged or package-manager-owned
binary. Use Homebrew to manage a Homebrew installation.

For version selection and installer options:

```sh
bash install.sh --help
```

## Verify the installation

```sh
chameleon --version
```

Find downloadable binaries and release notes in
[GitHub releases](https://github.com/soulcodex/chameleon/releases).

Continue with [your first personal harness](/getting-started/quickstart/).
