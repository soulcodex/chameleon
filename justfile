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
    schema_source_ref="${CHAMELEON_SCHEMA_SOURCE_REF:-}"
    ldflags="-X {{BUILDVERSION_PATH}}.source=dev -X {{BUILDVERSION_PATH}}.channel=dev"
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

# Run the complete Chameleon Go suite in pinned disposable Docker
test:
    #!/usr/bin/env bash
    set -euo pipefail
    root="{{LIBRARY_ROOT}}"
    image="docker.io/library/golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e"
    if ! command -v docker >/dev/null 2>&1; then
        printf 'Docker CLI is required to run Go tests; host test fallback is disabled.\n' >&2
        exit 1
    fi
    if ! docker image inspect "$image" >/dev/null 2>&1; then
        docker pull "$image"
    fi
    cache="$root/.tools/go-test"
    mkdir -p "$cache/home" "$cache/config" "$cache/cache" "$cache/data" "$cache/state" \
        "$cache/gomodcache" "$cache/gocache" "$cache/gopath"
    env -i PATH="${PATH}" \
        HOME="$cache/home" \
        XDG_CONFIG_HOME="$cache/config" \
        XDG_CACHE_HOME="$cache/cache" \
        XDG_DATA_HOME="$cache/data" \
        XDG_STATE_HOME="$cache/state" \
        GOENV=off \
        GOTELEMETRY=off \
        GOTOOLCHAIN=local \
        GOWORK=off \
        GOPROXY=https://proxy.golang.org,direct \
        GOSUMDB=sum.golang.org \
        GOMODCACHE="$cache/gomodcache" \
        GOCACHE="$cache/gocache" \
        GOPATH="$cache/gopath" \
        GOFLAGS="-mod=readonly" \
        go mod download
    docker run --rm --pull=never --network=none --read-only --cap-drop=ALL \
        --security-opt=no-new-privileges --pids-limit=384 --memory=3g \
        --user=65534:65534 --sysctl=net.ipv4.ip_unprivileged_port_start=0 \
        --add-host=api.github.com:127.0.0.1 \
        --tmpfs /tmp:rw,exec,nosuid,nodev,size=2g,mode=1777 \
        --mount "type=bind,source=$root,target=/src,readonly" \
        --mount "type=bind,source=$cache/gomodcache,target=/modules,readonly" \
        -e HOME=/tmp/home \
        -e XDG_CONFIG_HOME=/tmp/config \
        -e XDG_DATA_HOME=/tmp/data \
        -e XDG_CACHE_HOME=/tmp/cache \
        -e XDG_STATE_HOME=/tmp/state \
        -e GOENV=off \
        -e GOTELEMETRY=off \
        -e GOTOOLCHAIN=local \
        -e GOPROXY=off \
        -e GOSUMDB=off \
        -e GOWORK=off \
        -e "GOFLAGS=-mod=readonly -buildvcs=false" \
        -e GOMODCACHE=/modules \
        -e GOCACHE=/tmp/gocache \
        -e GOPATH=/tmp/gopath \
        -e CGO_ENABLED=1 \
        -e GOMAXPROCS=2 \
        --workdir /src \
        --entrypoint /bin/sh \
        "$image" \
        -c 'go test -count=1 -p=2 ./... && go test -race -count=1 -p=2 ./...'

# Run Go and Markdown quality gates
lint:
    @just lint-go
    @just lint-markdown

# Run Go formatting, vet, golangci-lint and deadcode reachability checks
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
    just lint-deadcode

# Run production deadcode reachability gate across supported release targets
lint-deadcode:
    #!/usr/bin/env bash
    set -euo pipefail
    "{{LIBRARY_ROOT}}/ci/quality/deadcode.sh"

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
