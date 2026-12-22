# Chameleon

Chameleon is a Go-native CLI for maintaining a portable personal agent
harness. It keeps rules, agents, MCP definitions, and skills in one
`chameleon.yaml` manifest and stages an OpenCode view from them.

## Install

Build from a source checkout on macOS 13+ or Linux on amd64/arm64. Host
prerequisites and pinned tools are described in
[local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md).

```bash
scripts/setup.sh --install
CHAMELEON_SCHEMA_SOURCE_REF="$(git rev-parse HEAD)" .tools/bin/just build
./bin/chameleon --help
```

The schema source identifies the immutable checked-out schemas used for
generated YAML. Without it, `just build` still builds the CLI, but `init`
cannot write a generated manifest.

## Quick start

Preview and initialize a fresh harness, check it offline, then preview and
stage ordinary OpenCode output:

```bash
./bin/chameleon init my-harness --dry-run
./bin/chameleon init my-harness
./bin/chameleon --root my-harness check
./bin/chameleon --root my-harness sync --dry-run
./bin/chameleon --root my-harness sync
```

Ordinary `sync` validates and stages output under the harness state folder
without reading or changing installed OpenCode configuration. Native changes
require an explicit `sync --apply`, which can reload OpenCode settings and start
or connect enabled MCP servers. See [OpenCode configuration](docs/dev/OPENCODE.md)
for apply, ownership, reload, and MCP behavior.

## Documentation

- [Documentation](https://docs.chameleon.soulcodex.link)
- [Command reference](docs/commands.md)
- [Usage skill](skills/chameleon-usage/SKILL.md)
- [Local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md)
- [Quality gates](docs/dev/QUALITY.md)
- [OpenCode configuration](docs/dev/OPENCODE.md)

## Contributing

See [Contributing](CONTRIBUTING.md) for contribution workflow and local
quality expectations.

## License

New Chameleon code is licensed under Apache-2.0. See [LICENSE](LICENSE) and
[NOTICE](NOTICE). Agentic material retained in this repository remains under
the MIT License. Its historical grant is preserved in [NOTICE](NOTICE).
Third-party components keep their own licenses. See
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
