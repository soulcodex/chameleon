# Chameleon — Command Runner
# Bootstrap pinned developer tools with: scripts/setup.sh --install

set shell := ["bash", "-euo", "pipefail", "-c"]
set dotenv-load := false

LIBRARY_ROOT := justfile_directory()
TOOLS_BIN := LIBRARY_ROOT / ".tools" / "bin"
MODULE_PATH := "github.com/soulcodex/chameleon"
BUILDVERSION_PATH := MODULE_PATH + "/internal/pkg/buildversion"

export PATH := TOOLS_BIN + ":" + env_var_or_default("PATH", "")
export GOTOOLCHAIN := "local"

# Show available commands
default:
    @just --list

# Check or install pinned local developer tools (scripts/setup.sh [--install])
setup *args:
    @"{{LIBRARY_ROOT}}/scripts/setup.sh" {{args}}

# Build the Chameleon CLI into bin/chameleon
build:
    #!/usr/bin/env bash
    set -euo pipefail
    version="$(<"{{LIBRARY_ROOT}}/VERSION")"
    mkdir -p "{{LIBRARY_ROOT}}/bin"
    go build \
        -ldflags "-X {{BUILDVERSION_PATH}}.version=${version} -X {{BUILDVERSION_PATH}}.source=dev" \
        -o "{{LIBRARY_ROOT}}/bin/chameleon" \
        ./cmd/chameleon

# Run the Chameleon Go tests
test:
    @go test ./...

# Run Go and Markdown quality gates
lint:
    @just lint-go
    @just lint-markdown

# Run Go formatting, vet and golangci-lint checks
lint-go:
    #!/usr/bin/env bash
    set -euo pipefail
    unformatted="$(gofmt -l cmd internal schemas)"
    if [[ -n "$unformatted" ]]; then
        printf 'Unformatted Go files:\n%s\n' "$unformatted" >&2
        exit 1
    fi
    go vet ./...
    golangci-lint config verify
    golangci-lint run ./...

# Check Markdown format, lint, and the 300 physical-line project cap
lint-markdown:
    #!/usr/bin/env bash
    set -euo pipefail
    website_owned_markdown=(
        "docs/agents.md"
        "docs/custom-rules.md"
        "docs/customization.md"
        "docs/getting-started/installation.md"
        "docs/index.md"
        "docs/profiles.md"
        "docs/skills.md"
        "docs/vendors.md"
    )
    failed=0
    while IFS= read -r -d '' file; do
        case "$file" in
            CHANGELOG.md) continue ;;
        esac
        skip=0
        for excluded in "${website_owned_markdown[@]}"; do
            if [[ "$file" == "$excluded" ]]; then
                skip=1
                break
            fi
        done
        if [[ "$skip" -eq 1 ]]; then
            continue
        fi
        lines="$(awk 'END { print NR }' "$file")"
        if [[ "$lines" -gt 300 ]]; then
            printf 'Markdown file exceeds 300 physical lines (%d): %s\n' "$lines" "$file" >&2
            failed=1
        fi
    done < <(git ls-files -z --cached --others --exclude-standard -- '*.md' '*.mdx')
    if [[ "$failed" -ne 0 ]]; then
        exit 1
    fi
    rumdl check .
    rumdl fmt --check .

# Format Chameleon Markdown files with pinned rumdl
fmt-markdown:
    @rumdl fmt .

# Install the independent pnpm documentation workspace from its lockfile
docs-install:
    pnpm --dir "{{LIBRARY_ROOT}}/website" install --frozen-lockfile

# Run the documentation development server on loopback port 4351
docs-dev:
    pnpm --dir "{{LIBRARY_ROOT}}/website" dev:docs

# Build documentation for the local preview
docs-build:
    pnpm --dir "{{LIBRARY_ROOT}}/website" build

# Check documentation types, components and source lint
docs-check:
    pnpm --dir "{{LIBRARY_ROOT}}/website" check

# Serve the built documentation with search on loopback port 4352
docs-preview:
    pnpm --dir "{{LIBRARY_ROOT}}/website" preview
