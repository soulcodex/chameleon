# Chameleon

Chameleon is a Go-native CLI for maintaining a portable personal agent-harness
repository. It provides the `help`, `version`, and `--version` command surface
with an inward manual-DI architecture, pinned quality gates, and one local
developer setup entrypoint.

## Install from source

Use a source checkout with macOS 13+ or Linux on amd64/arm64 and the documented
host prerequisites (Bash, curl, tar, and a SHA-256 utility):

```bash
scripts/setup.sh --install
.tools/bin/just build
./bin/chameleon --help
./bin/chameleon version
```

`scripts/setup.sh --check` verifies pinned tool availability offline without
writes. Setup prepares Go 1.27.5, golangci-lint 2.16.0, rumdl 0.4.2,
ShellCheck 0.12.0, and just 1.59.0 under ignored `.tools/`.

## Commands

```bash
chameleon --help
chameleon help
chameleon version
chameleon --version
```

Version output prints the product version and source identity. Local builds use
the `VERSION` file value and source `dev`. Exit codes are `0` for success, `1`
for validation findings or domain conflicts, and `2` for invocation or
incomplete output errors.

## Development

```bash
.tools/bin/just test
.tools/bin/just lint
```

## Documentation and contribution

- [Local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md)
- [Quality gates](docs/dev/QUALITY.md)
- [Command reference](docs/commands.md)
- [Contributing](CONTRIBUTING.md)

## License

New Chameleon code is Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
Agentic material retained in this repository remains under the MIT License in
[LICENSE-MIT](LICENSE-MIT).
