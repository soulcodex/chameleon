# Command Reference

## Chameleon CLI

Chameleon provides help and version identity commands.

### Help

```bash
chameleon --help
chameleon help
```

Help writes usage and available commands to stdout and exits `0`.

### Version

```bash
chameleon version
chameleon --version
```

Both forms print one line: `chameleon <version> (<source>)`. Local builds
inject the `VERSION` file value and source `dev`.

### Exit codes and streams

- `0`: success. Stdout carries requested help or version output.
- `1`: validation findings or domain conflict.
- `2`: invalid invocation or incomplete output I/O.

Invocation and write errors write a concise `Error:` line to stderr and do not
write partial success output.

## Development commands

Run `scripts/setup.sh --install` once to prepare pinned tools under `.tools/`.
See [local quality setup](dev/LOCAL_QUALITY_SETUP.md) and
[quality gates](dev/QUALITY.md).

```bash
scripts/setup.sh --check     # offline read-only pinned-tool check
scripts/setup.sh --install   # prepare pinned tools under .tools/
just setup                   # run setup script from a prepared checkout
just build                   # build bin/chameleon with VERSION/dev metadata
just test                    # run Go tests
just lint                    # run lint-go and lint-markdown
just lint-go                 # gofmt, go vet, golangci-lint verify and run
just lint-markdown           # rumdl check and format plus 300-line cap
just fmt-markdown            # format Chameleon Markdown with pinned rumdl
```

### Repository layout

```text
cmd/chameleon/main.go            process lifecycle only
cmd/di/di.go                     manual composition root
internal/application/            application use cases
internal/adapters/cli/cobra/     Cobra input mapping
internal/adapters/output/        report presentation
internal/pkg/buildversion/       injected product and source identity
scripts/setup.sh                 local developer tool bootstrap
docs/dev/                        setup and quality documentation
```
