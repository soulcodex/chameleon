<!-- rumdl-disable MD033 -->
<h1 align="center">
  <img src="website/documentation/src/assets/brand/chameleon-sticker.webp"
       alt="Chameleon" width="240">
</h1>

<p align="center">
  <a href="go.mod"><img
    src="https://img.shields.io/badge/Go-1.27.5-0969da"
    alt="Go: 1.27.5"></a>
  <a href="LICENSE"><img
    src="https://img.shields.io/badge/License-Apache--2.0-0969da"
    alt="License: Apache-2.0"></a>
</p>

<p align="center">
  <a href="https://docs.chameleon.soulcodex.link">Documentation</a> 📚
</p>
<!-- rumdl-enable MD033 -->

Chameleon is a Go-native CLI for maintaining a portable personal agent
harness. It keeps rules, agents, MCP definitions, and skills in one
`chameleon.yaml` manifest and stages tool-specific views through adapters.
OpenCode is the first supported adapter.

## Install

Chameleon runs on macOS and Linux on amd64 and arm64. Install with cURL + Bash:

<!-- x-release-please-start-version -->
```sh
curl -fsSL https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.1/install.sh | bash
```
<!-- x-release-please-end -->

Or install with Homebrew:

```sh
brew install soulcodex/tap/chameleon
```

The installer checks the selected archive against the release `SHA256SUMS`,
which detects corruption but does not authenticate the publisher. For
signature verification, download and inspect the script, then run
`sh install.sh --strict-signature`. The script and pinned key fingerprint are
the trust root.

## Quick start

Preview and initialize a fresh harness, check it offline, then preview and
stage ordinary output. This quick start is an OpenCode example. The `sync`
commands select `--adapter opencode` explicitly:

```bash
chameleon init my-harness --dry-run
chameleon init my-harness
chameleon --root my-harness check
chameleon --root my-harness sync --adapter opencode --dry-run
chameleon --root my-harness sync --adapter opencode
```

Ordinary `sync` validates and stages adapter output under the harness state
folder without reading or changing installed tool configuration. Native changes
require an explicit `sync --apply`, which reconciles the selected adapter
configuration root. For OpenCode, apply can reload OpenCode settings and start
or connect enabled MCP servers. See [OpenCode configuration](docs/dev/OPENCODE.md)
for apply, ownership, reload, and MCP behavior.

## Install the skill

<!-- x-release-please-start-version -->
```sh
npx skills add soulcodex/chameleon@v0.1.1 --skill chameleon-usage
```
<!-- x-release-please-end -->

## Contributing

See [Contributing](CONTRIBUTING.md) for contribution workflow and local
quality expectations.

## License

New Chameleon code is licensed under Apache-2.0. See [LICENSE](LICENSE) and
[NOTICE](NOTICE). Agentic material retained in this repository remains under
the MIT License. Its historical grant is preserved in [NOTICE](NOTICE).
Third-party components keep their own licenses. See
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
