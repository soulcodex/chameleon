# Contributing to Chameleon

Chameleon is a Go-native portable agent-harness manager. Contributions should
be small, single-purpose changes with clear understanding and ownership of the
result. If you use AI assistance, review the result and remain responsible for
its behavior, security, tests, and documentation.

## Local setup

Prepare the pinned developer tools from a source checkout:

```bash
scripts/setup.sh --install
```

Verify an existing checkout offline and without writes:

```bash
scripts/setup.sh --check
```

Setup supports macOS 13+ and Linux on amd64/arm64 and prepares Go 1.27.5,
golangci-lint 2.16.0, rumdl 0.4.2, ShellCheck 0.12.0, just 1.59.0, and deadcode
0.54.0 under the ignored `.tools/` directory. It never installs globally or
edits shell startup files. See [local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md)
for details.
`just test` requires Docker and runs the complete Go suite in the pinned
disposable compiler image with no host fallback; OpenCode-specific validation is
Docker-only too.

Prepared callers can run `.tools/bin/just` or `just` with recipe-local tool
resolution. Common commands:

```bash
just build            # build bin/chameleon with injected version and source metadata
just test             # run full uncached/race Go suite in pinned disposable Docker
just lint             # run lint-go and lint-markdown
just lint-go          # gofmt, go vet, golangci-lint verify/run, deadcode gate
just lint-markdown    # rumdl check, rumdl fmt --check, direct 300-line cap
just fmt-markdown     # format Chameleon Markdown with pinned rumdl
```

## Quality expectations

Follow [docs/dev/QUALITY.md](docs/dev/QUALITY.md). In particular:

- Keep Go files cohesive and within the 300-line target and 330-line hard cap,
  including tests and maintained examples.
- Keep domain and application packages inward-facing. Adapters own Cobra,
  parsers, filesystem, and rendering.
- Use named values for behavior-driving numbers and strings.
- Keep Chameleon Markdown files within 300 physical lines. Exemptions are
  limited to exact documented generated or website-owned paths.
- Keep shell scripts ShellCheck-clean at style severity with
  `--external-sources`, without suppressions.
- Add focused tests only where they prove observable behavior or a credible
  regression. Do not add tests that inspect lint or workflow configuration shape.
- Run the relevant build, vet, lint, format, and test commands before opening a
  pull request. Include concrete validation evidence in the PR description.

## Pull requests

- Keep each PR focused on one coherent change and avoid unrelated cleanup.
- For dependent work, use sibling pull requests against an aggregate
  `rollup/<workstream>` branch. Name each sibling
  `rollup/slice-<n>/<workstream>` and target it at the aggregate branch, then
  target the final aggregate pull request at `main`.
- Explain the behavior change, affected users and contributors, and validation
  run.
- Preserve user data, unowned files, and retained legacy notices.
- Update affected command and configuration documentation in the same change.
- Use Conventional Commit titles such as `feat(cli):`, `fix(setup):`, or
  `docs(quality):`.
- Do not add new CLAs, DCO sign-offs, credentials, release automation, or live
  publication changes without explicit owner authority.

## Licensing

New Chameleon code is licensed under Apache-2.0. See [LICENSE](LICENSE) and
[NOTICE](NOTICE). Agentic material retained in this repository remains under the
MIT License. Its historical grant is preserved in [NOTICE](NOTICE). By
contributing, you agree that new Chameleon contributions are provided under the
project's Apache-2.0 license.
