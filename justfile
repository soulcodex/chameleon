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
    root="{{LIBRARY_ROOT}}"
    version="$(<"${root}/VERSION")"
    schema_source_ref="${CHAMELEON_SCHEMA_SOURCE_REF:-}"
    ldflags="-X {{BUILDVERSION_PATH}}.version=${version} -X {{BUILDVERSION_PATH}}.source=dev -X {{BUILDVERSION_PATH}}.channel=dev"
    if [[ -n "$schema_source_ref" ]]; then
        if [[ ! "$schema_source_ref" =~ ^([0-9a-f]{40}|[0-9a-f]{64})$ ]]; then
            printf 'CHAMELEON_SCHEMA_SOURCE_REF must be a full lowercase commit ID.\n' >&2
            exit 1
        fi
        resolved="$(git -C "$root" rev-parse --verify --quiet "${schema_source_ref}^{commit}")" || {
            printf 'CHAMELEON_SCHEMA_SOURCE_REF does not name a local commit.\n' >&2
            exit 1
        }
        if [[ "$resolved" != "$schema_source_ref" ]]; then
            printf 'CHAMELEON_SCHEMA_SOURCE_REF must resolve to the exact full commit ID.\n' >&2
            exit 1
        fi
        worktree_schemas=""
        for path in "$root"/schemas/*.schema.json; do
            if [[ ! -f "$path" ]]; then
                printf 'Canonical schema suite is missing from schemas/.\n' >&2
                exit 1
            fi
            worktree_schemas+="${path#"$root"/}"$'\n'
        done
        commit_schemas="$(git -C "$root" ls-tree -r --name-only "$schema_source_ref" -- schemas | while IFS= read -r path; do
            if [[ "$path" == schemas/*.schema.json ]]; then
                printf '%s\n' "$path"
            fi
        done)"
        sorted_worktree="$(printf '%s' "$worktree_schemas" | LC_ALL=C sort)"
        sorted_commit="$(printf '%s\n' "$commit_schemas" | LC_ALL=C sort)"
        if [[ "$sorted_worktree" != "$sorted_commit" ]]; then
            printf 'Canonical schema suite file set differs from CHAMELEON_SCHEMA_SOURCE_REF.\n' >&2
            exit 1
        fi
        while IFS= read -r rel; do
            if [[ -z "$rel" ]]; then
                continue
            fi
            work_hash="$(git -C "$root" hash-object -- "$rel")"
            commit_hash="$(git -C "$root" rev-parse "$schema_source_ref:$rel")"
            if [[ "$work_hash" != "$commit_hash" ]]; then
                printf 'Canonical schema suite differs from CHAMELEON_SCHEMA_SOURCE_REF: %s\n' "$rel" >&2
                exit 1
            fi
        done <<< "$sorted_worktree"
        ldflags+=" -X {{BUILDVERSION_PATH}}.schemaSourceRef=${schema_source_ref}"
    fi
    mkdir -p "${root}/bin"
    go build \
        -ldflags "$ldflags" \
        -o "${root}/bin/chameleon" \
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
    unformatted="$(gofmt -l cmd internal schemas test)"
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
