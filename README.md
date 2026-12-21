# Chameleon

Chameleon is a Go-native CLI for maintaining a portable personal agent-harness
repository.

## Build from source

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

## Install a release binary

The standalone root `install.sh` installs a versioned release binary without
checkout helper files, Python, Go, sudo, or shell-startup edits. It requires
POSIX `sh`, `curl`, `tar`, standard file utilities, and a SHA-256 utility.

```sh
sh install.sh --version v0.1.0
sh install.sh --version v0.1.0 --strict-signature
sh install.sh --uninstall
```

The default destination is `$HOME/.local/bin/chameleon`; pass a clean
caller-writable `--bin-dir DIR` to select another directory. `--version`
defaults to the pinned `v0.1.0` tag and overrides it explicitly.
`--strict-signature` verifies `SHA256SUMS.sig` with the pinned release
certificate and full fingerprints before installing. Default checksum-only mode
detects corruption, but same-origin checksums do not authenticate the
publisher. Run `sh install.sh --help` for options and the pinned primary
fingerprint.

Upgrades require a regular single-link binary and matching receipt under
`.chameleon-install`. The installer stages verified bytes, retains the previous
binary and receipt before replacement, and refuses unmanaged, package-manager,
symlink, hardlink, modified, or unknown state. It does not use `--force` or
automatic rollback. `--uninstall` works offline and removes only proved owned
files while preserving unknown data and personal configuration.

## Commands

```bash
chameleon --help
chameleon help
chameleon version
chameleon --version
chameleon init [path] [--omit-router-file] [--dry-run] [--format text|json]
chameleon --root <harness> check [--format text|json]
chameleon --root <harness> doctor [--format text|json]
chameleon rules add <name> [--path <dotted>] [--format markdown] [--dry-run]
chameleon rules delete <name> [--path <dotted>] [--dry-run]
chameleon rules sync [--path <dotted>] [--dry-run]
chameleon agent add <id> [--dry-run]
chameleon agent delete <id> [--dry-run]
chameleon agent sync [--dry-run]
chameleon mcp add <id> --file <relative.yaml> [--dry-run]
chameleon mcp delete <id> [--dry-run]
chameleon mcp enable <id> [--dry-run]
chameleon mcp disable <id> [--dry-run]
chameleon mcp list [id] [--format text|json]
```

`init` safely initializes a harness without overwriting an existing manifest.
It preserves existing `AGENTS.md` bytes outside its one owned routing section,
creates minimal routing for missing files, and creates only the needed
directories. Generated YAML uses a version-pinned schema modeline. Local `dev`
builds require an explicitly verified immutable local schema source for
`init`, and release builds derive a `vX.Y.Z` schema tag from their injected release version.

`check` and `doctor` are one offline read-only validation engine. They validate
the canonical `chameleon.yaml` manifest, location defaults, declared rule and
agent sources, local skill Markdown resources, present `AGENTS.md` and
`ROUTER.md`, readable adapter settings, MCP syntax and environment-name
presence, OKF metadata profiles, duplicate role IDs, active Agent
description/body requirements, Markdown physical-line budgets, and present lock
structure. Without
`--root`, the nearest `chameleon.yaml` from the current directory upward is
selected. An invalid explicit root is never bypassed.

`rules add`, `rules delete`, and `rules sync` manage rule sources only inside
`locations.rules.folder`. The leaf name plus directory-only dotted `--path`
resolve once to a container-relative source and membership. `add` creates a
minimal draft Guidance source and refreshes lazy routing, `delete` removes one
registered regular source and its membership, and `sync` reconciles only the
configured container or selected `--path` subtree, pruning selected missing
membership and preserving unselected sources.

`agent add`, `agent delete`, and `agent sync` manage canonical Agent Markdown
sources inside `locations.agents.folder` by portable frontmatter id. `add`
derives and creates `<id>.md` as a minimal draft with relative membership,
`delete` resolves one registered regular source by id, and `sync` reconciles
the whole configured category without requiring filenames to match ids. Active
stable Agent sources require a non-whitespace description and body, while
drafts and unknown statuses remain inactive. Agent mutations leave `AGENTS.md`
and `ROUTER.md` byte-unchanged.

`mcp add`, `mcp delete`, `mcp enable`, `mcp disable`, and `mcp list` manage the
ordered `mcp.servers` array whose entries carry explicit unique portable ids.
`add` imports one confined harness-relative YAML server object unchanged and
persists it disabled, with stdio and streamable-http fields preserving
environment references, explicit nonsecret literals and distinct auth intents.
Mutations validate the complete proposed view and edit only declaration intent
through locked fail-fast manifest replacement. `check` and `doctor` report
enabled missing environment names as errors, disabled missing names and
non-loopback plain HTTP as warnings, and never print values. List prints only
id, transport and enabled. No MCP command starts, connects or authenticates a
server, reads credential values, or fetches schemas. Rule, agent and MCP
mutations share preflight, confinement, schema validation, locking, fail-fast
partial reports, and dry-run without writes.

Version output prints the product version and source identity. Ordinary local
builds report `dev` for both version and source. Exit codes are `0` for success with
no errors (warnings may exist), `1` for validation findings or domain conflicts,
and `2` for invocation, schema identity, root-selection, read, or incomplete I/O
errors including a partial mutation commit. Warnings are reported separately
from errors.

The canonical draft 2020-12 schema suite is embedded from `schemas/`. Editor
modelines and `$schema` comments are hints only and never select offline CLI
validation authority.

## Development

```bash
.tools/bin/just test
.tools/bin/just lint
```

`just test` requires Docker and runs the full Go suite in the pinned disposable
compiler image without host fallback; see [local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md).

## Documentation and contribution

- [Local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md)
- [Quality gates](docs/dev/QUALITY.md)
- [Command reference](docs/commands.md)
- [Contributing](CONTRIBUTING.md)

## License

New Chameleon code is Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
Agentic material retained in this repository remains under the MIT License.
Its historical grant is preserved in [NOTICE](NOTICE).

## Documentation website

The documentation uses Astro/Starlight in an independent pnpm workspace under
`website/`. Run `just docs-install`, `just docs-build`, then `just docs-preview`
to review built pages and search locally at `http://127.0.0.1:4352/`. See the
[website development guide](website/docs/DOCUMENTATION_WEBSITE.md) for tooling
and validation.
