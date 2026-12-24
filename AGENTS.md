# Chameleon — Agent Instructions

Chameleon is a Go-native portable personal agent-harness manager. Its repository
owns the Chameleon CLI, quality tooling, and developer setup.

Before acting, load only the documents whose triggers match the current task,
path or workflow from the table below. Read every matching row before editing,
running commands or changing external state. Do not preload unrelated documents.

| Trigger | Load |
| --- | --- |
| **Always**: every task, file, command and external action, including `website/` ownership boundaries | [Scope and ownership](docs/dev/QUALITY.md#scope-and-ownership) |
| **Boundary**: exact `.github/workflows/dispatch.installation-verification.yml` path or its hosted public installation check | [Installation verification](docs/dev/RELEASE.md#installation-verification) |
| **Boundary**: release, tag, asset or tap publication, hosted dispatch, live installation, signing or key use, recovery or retry | [Native release and Homebrew update](docs/dev/RELEASE.md) |
| Editing Go implementation, package boundaries, linter configuration, Go build or lint commands, or Go test layout and assertion style | [Go engineering guide](docs/dev/GO.md) |
| Adding, changing or debugging tests, mocks, fixtures, failure-sensitivity evidence or test admission | [Test admission](docs/dev/QUALITY.md#test-admission-and-failure-sensitivity) and [Docker-only test execution](docs/dev/QUALITY.md#docker-only-test-execution) |
| Editing Markdown, README, AGENTS, CONTRIBUTING, command docs or skills prose, or checking Markdown format or line limits | [Project Markdown](docs/dev/QUALITY.md#project-markdown) |
| Editing shell scripts in `scripts/` or `install.sh`, or checking ShellCheck style | [Shell and workflow checks](docs/dev/QUALITY.md#shell-and-workflow-checks) |
| Changing workflows, CI checks, protected controls or required status contexts | [Shell and workflow checks](docs/dev/QUALITY.md#shell-and-workflow-checks) and [CI mapping](docs/dev/QUALITY.md#ci-mapping) |
| Setting up local tools, `.tools/` pins or provenance, `scripts/setup.sh` modes or offline tool checks | [Local quality setup](docs/dev/LOCAL_QUALITY_SETUP.md) |
| Editing Python helpers or tests under `ci/`, or their locked format, lint, size or type gates | [Python helper quality](docs/dev/QUALITY.md#python-helper-quality) |
| Changing OpenCode configuration selection, manifest integration, rendering, explicit apply, ownership receipts or selected-root check/doctor | [OpenCode adapter guide](docs/dev/OPENCODE.md) |
| Changing skill install, add, restore, update, import, remove, delete or metadata recovery | [Skill acquisition and restore](docs/dev/SKILLS_ACQUISITION.md) |
| Changing skill lock, declarations, content digests, profiles, metadata, offline query or ownership receipts | [Skills lock and integrity](docs/dev/SKILLS_LOCK.md) |
| Changing skill relocation (`skill move`), offline profile staging or organization | [Skill organization and offline staging](docs/dev/SKILLS_ORGANIZATION.md) |
| Changing CLI commands, flags, help, configuration or developer command recipes | [Command reference](docs/commands.md) |
| Changing contribution workflow, pull requests, commit titles or licensing | [Contributing](CONTRIBUTING.md) |
