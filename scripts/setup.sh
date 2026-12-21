#!/usr/bin/env bash
set -euo pipefail

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

SCRIPT_DIR="${BASH_SOURCE[0]%/*}"
if [[ "$SCRIPT_DIR" == "${BASH_SOURCE[0]}" ]]; then
  SCRIPT_DIR="."
fi
SCRIPT_DIR="$(cd "$SCRIPT_DIR" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
readonly SCRIPT_DIR ROOT_DIR

readonly TOOLS_DIR="$ROOT_DIR/.tools"
readonly TOOLS_BIN="$TOOLS_DIR/bin"
readonly TOOLS_TREE="$TOOLS_DIR/tools"
readonly GO_STATE_DIR="$TOOLS_DIR/go-state"
readonly GO_STATE_SUBDIRS=(home xdg-config xdg-cache xdg-data xdg-state gopath gocache gomodcache tmp)
readonly TOOL_ORDER="go golangci-lint rumdl shellcheck just deadcode"
readonly TOOL_MARKER_NAME=".chameleon-tool"
readonly GO_VERSION="1.27.5"
readonly GOLANGCI_VERSION="2.16.0"
readonly RUMDL_VERSION="0.4.2"
readonly SHELLCHECK_VERSION="0.12.0"
readonly JUST_VERSION="1.59.0"
readonly DEADCODE_VERSION="0.54.0"
readonly DEADCODE_MODULE="golang.org/x/tools"
readonly DEADCODE_MODULE_VERSION="v0.54.0"
readonly DEADCODE_PACKAGE="golang.org/x/tools/cmd/deadcode"
readonly DEADCODE_MODULE_SUM="h1:tT+OZzQ57B3lzu8qJEP7Wuw9EENlPGHJp/r5wQk2JYY="

GO_STATE_ENV=(
  env -i
  "PATH=$TOOLS_BIN:/usr/bin:/bin"
  "HOME=$GO_STATE_DIR/home"
  "XDG_CONFIG_HOME=$GO_STATE_DIR/xdg-config"
  "XDG_CACHE_HOME=$GO_STATE_DIR/xdg-cache"
  "XDG_DATA_HOME=$GO_STATE_DIR/xdg-data"
  "XDG_STATE_HOME=$GO_STATE_DIR/xdg-state"
  "TMPDIR=$GO_STATE_DIR/tmp"
  "GOPATH=$GO_STATE_DIR/gopath"
  "GOCACHE=$GO_STATE_DIR/gocache"
  "GOMODCACHE=$GO_STATE_DIR/gomodcache"
  "GOTMPDIR=$GO_STATE_DIR/tmp"
  GOENV=off
  GOTOOLCHAIN=local
  GOWORK=off
  GO111MODULE=on
  CGO_ENABLED=0
  LC_ALL=C
)

asset_spec() {
  case "$1" in
    darwin-arm64:go)
      printf '%s %s\n' \
        "https://go.dev/dl/go${GO_VERSION}.darwin-arm64.tar.gz" \
        'fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0'
      ;;
    darwin-arm64:golangci-lint)
      printf '%s %s\n' \
        "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_VERSION}/golangci-lint-${GOLANGCI_VERSION}-darwin-arm64.tar.gz" \
        '8f3104e0d219eab74e020263cc3b7a19f5b8868bbf4778ccce2eaaa86bfe5bcf'
      ;;
    darwin-arm64:rumdl)
      printf '%s %s\n' \
        "https://github.com/rvben/rumdl/releases/download/v${RUMDL_VERSION}/rumdl-v${RUMDL_VERSION}-aarch64-apple-darwin.tar.gz" \
        '955132f6a20e44fcfb1bac4b1ae53996e463b00679ee27fb752f4f70c70531b6'
      ;;
    darwin-arm64:shellcheck)
      printf '%s %s\n' \
        "https://github.com/koalaman/shellcheck/releases/download/v${SHELLCHECK_VERSION}/shellcheck-v${SHELLCHECK_VERSION}.darwin.aarch64.tar.gz" \
        'c014f7e5f766d68c9ce6f2cd322f8c2b7e531dc7ad7f008b30ec76b6d606a307'
      ;;
    darwin-arm64:just)
      printf '%s %s\n' \
        "https://github.com/casey/just/releases/download/${JUST_VERSION}/just-${JUST_VERSION}-aarch64-apple-darwin.tar.gz" \
        '6574cea774ed4cae12e24b6aa11857de33e80dab4667cf628fd5840df96a2a9d'
      ;;
    darwin-amd64:go)
      printf '%s %s\n' \
        "https://go.dev/dl/go${GO_VERSION}.darwin-amd64.tar.gz" \
        '830cfc7aa9cac957f03908131bee2a0e0e5d5b22f1596e2b5dcdd8740e1ee597'
      ;;
    darwin-amd64:golangci-lint)
      printf '%s %s\n' \
        "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_VERSION}/golangci-lint-${GOLANGCI_VERSION}-darwin-amd64.tar.gz" \
        '7710ab59de86192b35ec8426689c2f872a76ee4bd9bb32d1b5250a46bcdbe073'
      ;;
    darwin-amd64:rumdl)
      printf '%s %s\n' \
        "https://github.com/rvben/rumdl/releases/download/v${RUMDL_VERSION}/rumdl-v${RUMDL_VERSION}-x86_64-apple-darwin.tar.gz" \
        'd3791b32dfd07b471e38d2a560a520009e641e074adc84960ae999efba75093d'
      ;;
    darwin-amd64:shellcheck)
      printf '%s %s\n' \
        "https://github.com/koalaman/shellcheck/releases/download/v${SHELLCHECK_VERSION}/shellcheck-v${SHELLCHECK_VERSION}.darwin.x86_64.tar.gz" \
        '5d7d970bb3b1f4bbc085bb832931732628969873df9e13678cd0204ab540fc65'
      ;;
    darwin-amd64:just)
      printf '%s %s\n' \
        "https://github.com/casey/just/releases/download/${JUST_VERSION}/just-${JUST_VERSION}-x86_64-apple-darwin.tar.gz" \
        '036ead9df9bc31dbae9934ae3b4236ed124d0bafcffd33439460ae084d5c9cb7'
      ;;
    linux-arm64:go)
      printf '%s %s\n' \
        "https://go.dev/dl/go${GO_VERSION}.linux-arm64.tar.gz" \
        '6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb'
      ;;
    linux-arm64:golangci-lint)
      printf '%s %s\n' \
        "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_VERSION}/golangci-lint-${GOLANGCI_VERSION}-linux-arm64.tar.gz" \
        '528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066'
      ;;
    linux-arm64:rumdl)
      printf '%s %s\n' \
        "https://github.com/rvben/rumdl/releases/download/v${RUMDL_VERSION}/rumdl-v${RUMDL_VERSION}-aarch64-unknown-linux-musl.tar.gz" \
        'a38b39d67e650c1e8133df66a0eed2406a7ed441aec0cd12e4e1381ef8b4c810'
      ;;
    linux-arm64:shellcheck)
      printf '%s %s\n' \
        "https://github.com/koalaman/shellcheck/releases/download/v${SHELLCHECK_VERSION}/shellcheck-v${SHELLCHECK_VERSION}.linux.aarch64.tar.gz" \
        '67c620344c90f87fe229844d537bc45499c9e6bb93efeb136d0ccf05b6f51aed'
      ;;
    linux-arm64:just)
      printf '%s %s\n' \
        "https://github.com/casey/just/releases/download/${JUST_VERSION}/just-${JUST_VERSION}-aarch64-unknown-linux-musl.tar.gz" \
        '23871b1702bfd550fb5f901778fd4290ecf2ee034a45a889fbe96d89b188086d'
      ;;
    linux-amd64:go)
      printf '%s %s\n' \
        "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" \
        '174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91'
      ;;
    linux-amd64:golangci-lint)
      printf '%s %s\n' \
        "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_VERSION}/golangci-lint-${GOLANGCI_VERSION}-linux-amd64.tar.gz" \
        '9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758'
      ;;
    linux-amd64:rumdl)
      printf '%s %s\n' \
        "https://github.com/rvben/rumdl/releases/download/v${RUMDL_VERSION}/rumdl-v${RUMDL_VERSION}-x86_64-unknown-linux-musl.tar.gz" \
        '0e095a6c1f26f59fb9afbd5e330ace2fb6a389f8b04faa808d562d02bd95ea35'
      ;;
    linux-amd64:shellcheck)
      printf '%s %s\n' \
        "https://github.com/koalaman/shellcheck/releases/download/v${SHELLCHECK_VERSION}/shellcheck-v${SHELLCHECK_VERSION}.linux.x86_64.tar.gz" \
        '11b3672390576d2dc9d7172d52d51a90f917100b07e0f840a1a96bcc6bc9294e'
      ;;
    linux-amd64:just)
      printf '%s %s\n' \
        "https://github.com/casey/just/releases/download/${JUST_VERSION}/just-${JUST_VERSION}-x86_64-unknown-linux-musl.tar.gz" \
        '409044617b6f06517c1035e55ca38c8c856ff8b650e41bc2aa1ef82d5903a23e'
      ;;
  esac
}

# ---------------------------------------------------------------------------
# Runtime state
# ---------------------------------------------------------------------------

HOST_ID=""
SHA256_KIND=""
SHA256_BIN=""
SCRATCH=""
MODE=""
GO_STATE_BOOTSTRAP_ATTEMPTED=0

# ---------------------------------------------------------------------------
# Usage and diagnostics
# ---------------------------------------------------------------------------

err() {
  printf 'Error: %s\n' "$*" >&2
}

usage() {
  printf '%s\n' \
    'Usage: scripts/setup.sh [--check | --install]' \
    '  --check    Verify pinned tools offline without writes (default)' \
    '  --install  Prepare pinned tools under .tools/' \
    '  -h, --help Show this help'
}

cleanup() {
  if [[ -n "${SCRATCH:-}" && -d "$SCRATCH" ]]; then
    rm -rf "$SCRATCH"
  fi
}

remaining_after() {
  local target="$1"
  local tool seen=0 list=""

  for tool in $TOOL_ORDER; do
    if [[ "$tool" == "$target" ]]; then
      seen=1
      continue
    fi
    if [[ "$seen" -eq 1 ]]; then
      list="${list:+$list, }$tool"
    fi
  done
  printf '%s\n' "${list:-none}"
}

report_failure() {
  local remaining

  remaining="$(remaining_after "$1")"
  printf 'Setup stopped. Prepared: %s. Failed: %s. Remaining: %s\n' "${2:-none}" "$1" "$remaining" >&2
}

# ---------------------------------------------------------------------------
# Shared metadata and integrity helpers
# ---------------------------------------------------------------------------

tool_version() {
  case "$1" in
    go)
      printf '%s\n' "$GO_VERSION"
      ;;
    golangci-lint)
      printf '%s\n' "$GOLANGCI_VERSION"
      ;;
    rumdl)
      printf '%s\n' "$RUMDL_VERSION"
      ;;
    shellcheck)
      printf '%s\n' "$SHELLCHECK_VERSION"
      ;;
    just)
      printf '%s\n' "$JUST_VERSION"
      ;;
    deadcode)
      printf '%s\n' "$DEADCODE_VERSION"
      ;;
  esac
}

tool_layout() {
  case "$1" in
    go)
      printf '1|bin/go\n'
      ;;
    golangci-lint|shellcheck)
      printf '1|%s\n' "$1"
      ;;
    rumdl|just|deadcode)
      printf '0|%s\n' "$1"
      ;;
  esac
}

tool_links() {
  case "$1" in
    go)
      printf 'go|bin/go\ngofmt|bin/gofmt\n'
      ;;
    golangci-lint|shellcheck|rumdl|just|deadcode)
      printf '%s|%s\n' "$1" "$1"
      ;;
  esac
}

tool_provenance() {
  local tool="$1"
  local spec

  if [[ "$tool" == "deadcode" ]]; then
    printf 'source:%s@%s:%s\n' "$DEADCODE_MODULE" "$DEADCODE_MODULE_VERSION" "$DEADCODE_MODULE_SUM"
    return 0
  fi
  spec="$(asset_spec "$HOST_ID:$tool")"
  printf '%s\n' "${spec#* }"
}

go_state_mode_file() {
  case "$HOST_ID" in
    darwin-*)
      printf '%s\n' "$GO_STATE_DIR/home/Library/Application Support/go/telemetry/mode"
      ;;
    linux-*)
      printf '%s\n' "$GO_STATE_DIR/xdg-config/go/telemetry/mode"
      ;;
    *)
      return 1
      ;;
  esac
}

go_state_mode_valid() {
  local mode_file content

  mode_file="$(go_state_mode_file)" || return 1
  if [[ -L "$mode_file" || ! -f "$mode_file" || ! -r "$mode_file" ]]; then
    return 1
  fi
  content="$(cat "$mode_file" 2>/dev/null)" || return 1
  [[ "$content" =~ ^off(\ [0-9]{4}-[0-9]{2}-[0-9]{2})?$ ]]
}

go_state_ready() {
  local sub path

  if [[ -L "$GO_STATE_DIR" || ! -d "$GO_STATE_DIR" ]]; then
    return 1
  fi
  for sub in "${GO_STATE_SUBDIRS[@]}"; do
    path="$GO_STATE_DIR/$sub"
    if [[ -L "$path" || ! -d "$path" ]]; then
      return 1
    fi
  done
  go_state_mode_valid
}

ensure_go_state_dirs() {
  local sub path mode_file

  if [[ -L "$GO_STATE_DIR" || ( -e "$GO_STATE_DIR" && ! -d "$GO_STATE_DIR" ) ]]; then
    err "incompatible .tools path: $GO_STATE_DIR"
    return 1
  fi
  if ! mkdir -p "$GO_STATE_DIR"; then
    err "failed to create Go state: $GO_STATE_DIR"
    return 1
  fi
  for sub in "${GO_STATE_SUBDIRS[@]}"; do
    path="$GO_STATE_DIR/$sub"
    if [[ -L "$path" || ( -e "$path" && ! -d "$path" ) ]]; then
      err "incompatible Go state path: $path"
      return 1
    fi
    if ! mkdir -p "$path"; then
      err "failed to create Go state path: $path"
      return 1
    fi
  done
  mode_file="$(go_state_mode_file)" || return 1
  if [[ -L "$mode_file" || ( -e "$mode_file" && ! -f "$mode_file" ) ]]; then
    err "incompatible Go telemetry mode path: $mode_file"
    return 1
  fi
}

go_state_init() {
  local go_bin="$1"
  shift

  "${GO_STATE_ENV[@]}" "$go_bin" "$@"
}

go_state_probe() {
  local go_bin="$1"
  shift

  if ! go_state_ready; then
    err 'owned Go telemetry off state is not ready'
    return 1
  fi
  "${GO_STATE_ENV[@]}" GOPROXY=off GOSUMDB=off GOFLAGS=-mod=readonly "$go_bin" "$@"
}

go_state_install() {
  local go_bin="$1"
  local gobin="$2"
  shift 2

  "${GO_STATE_ENV[@]}" GOBIN="$gobin" GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org \
    "$go_bin" "$@"
}

prepare_go_state() {
  local go_bin="$1"

  if [[ ! -f "$go_bin" || ! -x "$go_bin" ]]; then
    err "Go executable unavailable for owned telemetry state: $go_bin"
    return 1
  fi
  if go_state_ready; then
    return 0
  fi
  ensure_go_state_dirs || return 1
  if ! go_state_init "$go_bin" telemetry off; then
    err 'failed to prepare owned Go telemetry off state'
    return 1
  fi
  if ! go_state_mode_valid; then
    err "owned Go telemetry mode is not off: $(go_state_mode_file)"
    return 1
  fi
}

resolve_go_bin() {
  local managed_dir="$TOOLS_TREE/go-$GO_VERSION"
  local managed="$managed_dir/bin/go"
  local marker="$managed_dir/$TOOL_MARKER_NAME"
  local spec expected m_version="" m_host="" m_sha=""

  if [[ -e "$managed_dir" || -L "$managed_dir" ]]; then
    if [[ -L "$managed_dir" || ! -d "$managed_dir" || ! -f "$marker" ]]; then
      return 1
    fi
    spec="$(asset_spec "$HOST_ID:go")"
    expected="${spec#* }"
    if [[ -z "$expected" || "$expected" == "$spec" ]]; then
      return 1
    fi
    IFS=' ' read -r m_version m_host m_sha < "$marker" || true
    if [[ "$m_version" != "$GO_VERSION" || "$m_host" != "$HOST_ID" || "$m_sha" != "$expected" ]]; then
      return 1
    fi
    if [[ ! -f "$managed" || ! -x "$managed" ]]; then
      return 1
    fi
    printf '%s\n' "$managed"
    return 0
  fi
  if command -v go >/dev/null 2>&1; then
    command -v go
    return 0
  fi
  return 1
}

verify_tool() {
  local tool="$1"
  local bin="$2"
  local out=""
  local go_bin goos goarch expected_line

  case "$tool" in
    go)
      out="$(go_state_probe "$bin" version 2>/dev/null)" || return 1
      [[ "$out" == "go version go${GO_VERSION} "* ]]
      ;;
    golangci-lint)
      out="$("$bin" --version 2>/dev/null)" || return 1
      [[ "$out" == *"golangci-lint has version ${GOLANGCI_VERSION} "* ]]
      ;;
    rumdl)
      out="$("$bin" --version 2>/dev/null)" || return 1
      [[ "$out" == "rumdl ${RUMDL_VERSION}" ]]
      ;;
    shellcheck)
      out="$("$bin" --version 2>/dev/null)" || return 1
      [[ "$out" == *$'\n'"version: ${SHELLCHECK_VERSION}"$'\n'* ]]
      ;;
    just)
      out="$("$bin" --version 2>/dev/null)" || return 1
      [[ "$out" == "just ${JUST_VERSION}" ]]
      ;;
    deadcode)
      go_bin="$(resolve_go_bin)" || return 1
      out="$(go_state_probe "$go_bin" version -m "$bin" 2>/dev/null)" || return 1
      case "$HOST_ID" in
        darwin-*) goos="darwin" ;;
        linux-*) goos="linux" ;;
        *) return 1 ;;
      esac
      case "$HOST_ID" in
        *-amd64) goarch="amd64" ;;
        *-arm64) goarch="arm64" ;;
        *) return 1 ;;
      esac
      [[ "$out" == *": go${GO_VERSION}"$'\n'* ]] || return 1
      expected_line=$'\n\tpath\t'"$DEADCODE_PACKAGE"$'\n'
      [[ "$out" == *"$expected_line"* ]] || return 1
      expected_line=$'\n\tmod\t'"$DEADCODE_MODULE"$'\t'"$DEADCODE_MODULE_VERSION"$'\t'"$DEADCODE_MODULE_SUM"$'\n'
      [[ "$out" == *"$expected_line"* ]] || return 1
      expected_line=$'\n\tbuild\tCGO_ENABLED=0\n'
      [[ "$out" == *"$expected_line"* ]] || return 1
      expected_line=$'\n\tbuild\tGOOS='"$goos"$'\n'
      [[ "$out" == *"$expected_line"* ]] || return 1
      expected_line=$'\n\tbuild\tGOARCH='"$goarch"$'\n'
      [[ "$out" == *"$expected_line"* ]]
      ;;
  esac
}

sha256_file() {
  local out

  if [[ "$SHA256_KIND" == "shasum" ]]; then
    out="$("$SHA256_BIN" -a 256 "$1")" || return 1
  else
    out="$("$SHA256_BIN" "$1")" || return 1
  fi
  printf '%s\n' "${out%% *}"
}

# ---------------------------------------------------------------------------
# Host and path preflight
# ---------------------------------------------------------------------------

check_host_prerequisites() {
  local cmd

  for cmd in uname curl tar readlink; do
    if ! command -v "$cmd" >/dev/null 2>&1; then
      err "required host prerequisite missing: $cmd"
      exit 2
    fi
  done
  if command -v sha256sum >/dev/null 2>&1; then
    SHA256_KIND="sha256sum"
    SHA256_BIN="$(command -v sha256sum)"
  elif command -v shasum >/dev/null 2>&1; then
    SHA256_KIND="shasum"
    SHA256_BIN="$(command -v shasum)"
  else
    err 'required host prerequisite missing: sha256sum or shasum'
    exit 2
  fi
}

preflight_host() {
  local os arch major macos_version

  os="$(uname -s)"
  arch="$(uname -m)"
  case "$os:$arch" in
    Darwin:arm64)
      HOST_ID="darwin-arm64"
      ;;
    Darwin:x86_64)
      HOST_ID="darwin-amd64"
      ;;
    Linux:aarch64|Linux:arm64)
      HOST_ID="linux-arm64"
      ;;
    Linux:x86_64)
      HOST_ID="linux-amd64"
      ;;
    *)
      err "unsupported host $os/$arch (supported: macOS 13+ and Linux on amd64/arm64)"
      exit 2
      ;;
  esac
  if [[ "$os" == "Darwin" ]]; then
    if ! command -v sw_vers >/dev/null 2>&1; then
      err "required host prerequisite missing: sw_vers"
      exit 2
    fi
    macos_version="$(sw_vers -productVersion)"
    major="${macos_version%%.*}"
    case "$major" in
      ''|*[!0-9]*)
        err "could not determine macOS version (found $macos_version)"
        exit 2
        ;;
    esac
    if [[ "$major" -lt 13 ]]; then
      err "Go 1.27 requires macOS 13 or newer (found $macos_version)"
      exit 2
    fi
  fi
}

check_tools_root() {
  local path sub

  if [[ -e "$TOOLS_DIR" || -L "$TOOLS_DIR" ]]; then
    if [[ -L "$TOOLS_DIR" || ! -d "$TOOLS_DIR" ]]; then
      err "incompatible .tools path: $TOOLS_DIR"
      exit 1
    fi
  fi
  for path in "$TOOLS_BIN" "$TOOLS_TREE" "$GO_STATE_DIR"; do
    if [[ -e "$path" || -L "$path" ]]; then
      if [[ -L "$path" || ! -d "$path" ]]; then
        err "incompatible .tools path: $path"
        exit 1
      fi
    fi
  done
  if [[ -d "$GO_STATE_DIR" ]]; then
    for sub in "${GO_STATE_SUBDIRS[@]}"; do
      path="$GO_STATE_DIR/$sub"
      if [[ -e "$path" || -L "$path" ]]; then
        if [[ -L "$path" || ! -d "$path" ]]; then
          err "incompatible .tools path: $path"
          exit 1
        fi
      fi
    done
  fi
}

# ---------------------------------------------------------------------------
# Read-only classification and checking
# ---------------------------------------------------------------------------

classify_tool() {
  local tool="$1"
  local version layout bin_rel dir provenance marker
  local m_version="" m_host="" m_sha=""
  local links link_name link_rel link target
  local dir_exists=0 links_any=0 links_all_present=1 ext=""

  version="$(tool_version "$tool")"
  layout="$(tool_layout "$tool")"
  bin_rel="${layout#*|}"
  dir="$TOOLS_TREE/$tool-$version"
  provenance="$(tool_provenance "$tool")"
  if [[ -z "$provenance" ]]; then
    printf 'conflict missing expected provenance: %s\n' "$tool"
    return 0
  fi
  if [[ -e "$dir" || -L "$dir" ]]; then
    dir_exists=1
  fi
  links="$(tool_links "$tool")"
  while IFS='|' read -r link_name link_rel; do
    if [[ -z "$link_name" ]]; then
      continue
    fi
    target="../tools/$tool-$version/$link_rel"
    link="$TOOLS_BIN/$link_name"
    if [[ -e "$link" || -L "$link" ]]; then
      links_any=1
      if [[ ! -L "$link" ]]; then
        printf 'conflict incompatible path: %s\n' "$link"
        return 0
      fi
      if [[ "$(readlink "$link")" != "$target" ]]; then
        printf 'conflict incompatible path: %s\n' "$link"
        return 0
      fi
    else
      links_all_present=0
    fi
  done <<< "$links"
  if [[ "$dir_exists" -eq 0 && "$links_any" -eq 0 ]]; then
    if [[ "$tool" != "just" && "$tool" != "deadcode" ]]; then
      if ext="$(command -v "$tool" 2>/dev/null)" && [[ -n "$ext" ]]; then
        if [[ "$tool" == "go" ]] && ! go_state_ready; then
          if [[ "$MODE" == "install" && "${GO_STATE_BOOTSTRAP_ATTEMPTED:-0}" == "1" ]]; then
            printf 'missing pinned %s not found\n' "$version"
            return 0
          fi
          printf 'state missing owned Go telemetry off state\n'
          return 0
        fi
        if verify_tool "$tool" "$ext"; then
          printf 'external %s\n' "$ext"
          return 0
        fi
      fi
    fi
    printf 'missing pinned %s not found\n' "$version"
    return 0
  fi
  if [[ "$dir_exists" -eq 1 ]]; then
    if [[ -L "$dir" || ! -d "$dir" ]]; then
      printf 'conflict incompatible path: %s\n' "$dir"
      return 0
    fi
    marker="$dir/$TOOL_MARKER_NAME"
    if [[ ! -f "$marker" ]]; then
      printf 'conflict missing tool state marker: %s\n' "$dir"
      return 0
    fi
    IFS=' ' read -r m_version m_host m_sha < "$marker" || true
    if [[ "$m_version" != "$version" || "$m_host" != "$HOST_ID" || "$m_sha" != "$provenance" ]]; then
      printf 'conflict mismatched tool state marker: %s\n' "$dir"
      return 0
    fi
    if [[ "$tool" == "go" || "$tool" == "deadcode" ]]; then
      if ! go_state_ready; then
        printf 'state missing owned Go telemetry off state\n'
        return 0
      fi
    fi
    if [[ "$tool" == "deadcode" ]] && ! resolve_go_bin >/dev/null 2>&1; then
      printf 'conflict cannot verify deadcode without prepared Go\n'
      return 0
    fi
    if [[ ! -f "$dir/$bin_rel" || ! -x "$dir/$bin_rel" ]] || ! verify_tool "$tool" "$dir/$bin_rel"; then
      printf 'conflict invalid managed binary: %s\n' "$dir/$bin_rel"
      return 0
    fi
    if [[ "$links_all_present" -eq 1 ]]; then
      printf 'ready .tools\n'
    else
      printf 'repair .tools links missing\n'
    fi
    return 0
  fi
  printf 'missing incomplete local state\n'
}

plan_tools() {
  local tool result status detail plan=""

  for tool in $TOOL_ORDER; do
    result="$(classify_tool "$tool")"
    status="${result%% *}"
    detail="${result#* }"
    if [[ "$status" == "conflict" ]]; then
      printf '%s|%s|%s\n' "$tool" "$status" "$detail" >&2
      return 1
    fi
    plan="${plan}${tool}|${status}|${detail}"$'\n'
  done
  printf '%s' "$plan"
}

run_check() {
  local tool result status detail version failed=0

  printf 'Checking pinned tools for %s\n' "$HOST_ID"
  for tool in $TOOL_ORDER; do
    version="$(tool_version "$tool")"
    result="$(classify_tool "$tool")"
    status="${result%% *}"
    detail="${result#* }"
    case "$status" in
      ready|external)
        printf 'ready    %-14s %s (%s)\n' "$tool" "$version" "$detail"
        ;;
      repair|missing)
        printf 'missing  %-14s %s (%s)\n' "$tool" "$version" "$detail"
        failed=1
        ;;
      conflict|state)
        printf 'conflict %-14s %s (%s)\n' "$tool" "$version" "$detail"
        failed=1
        ;;
    esac
  done
  if [[ "$failed" -ne 0 ]]; then
    printf 'Run scripts/setup.sh --install to prepare missing pinned tools.\n' >&2
    return 1
  fi
}

# ---------------------------------------------------------------------------
# Installation and link repair
# ---------------------------------------------------------------------------

ensure_links() {
  local tool="$1"
  local version="$2"
  local links link_name link_rel target link

  links="$(tool_links "$tool")"
  while IFS='|' read -r link_name link_rel; do
    if [[ -z "$link_name" ]]; then
      continue
    fi
    target="../tools/$tool-$version/$link_rel"
    link="$TOOLS_BIN/$link_name"
    if [[ -L "$link" && "$(readlink "$link")" == "$target" ]]; then
      continue
    fi
    if [[ -e "$link" || -L "$link" ]]; then
      err "incompatible path: $link"
      return 1
    fi
    if ! ln -s "$target" "$link"; then
      err "failed to create link: $link"
      return 1
    fi
  done <<< "$links"
}

install_tool() {
  local tool="$1"
  local scratch="$2"
  local version layout strip_components bin_rel dir spec url sha
  local archive actual extract

  version="$(tool_version "$tool")"
  layout="$(tool_layout "$tool")"
  strip_components="${layout%%|*}"
  bin_rel="${layout#*|}"
  dir="$TOOLS_TREE/$tool-$version"
  spec="$(asset_spec "$HOST_ID:$tool")"
  url="${spec%% *}"
  sha="${spec#* }"
  if [[ -z "$url" || -z "$sha" || "$url" == "$spec" ]]; then
    err "no pinned asset for $HOST_ID:$tool"
    return 1
  fi
  archive="$scratch/$tool.tar.gz"
  printf 'fetch    %-14s %s\n' "$tool" "$version"
  if ! curl -fsSL --proto '=https' --tlsv1.2 -o "$archive" "$url"; then
    err "download failed for $tool"
    return 1
  fi
  if ! actual="$(sha256_file "$archive")"; then
    err "checksum failed for $tool"
    return 1
  fi
  if [[ "$actual" != "$sha" ]]; then
    err "checksum mismatch for $tool (expected $sha, got $actual)"
    return 1
  fi
  extract="$scratch/extract-$tool"
  mkdir -p "$extract"
  if [[ "$strip_components" == "1" ]]; then
    if ! tar -xzf "$archive" -C "$extract" --strip-components=1; then
      err "extraction failed for $tool"
      return 1
    fi
  else
    if ! tar -xzf "$archive" -C "$extract"; then
      err "extraction failed for $tool"
      return 1
    fi
  fi
  if [[ "$tool" == "go" ]] && ! prepare_go_state "$extract/$bin_rel"; then
    err "failed to prepare Go telemetry state for $tool"
    return 1
  fi
  if [[ ! -f "$extract/$bin_rel" ]] || ! verify_tool "$tool" "$extract/$bin_rel"; then
    err "extracted $tool does not match pinned version $version"
    return 1
  fi
  if ! printf '%s %s %s\n' "$version" "$HOST_ID" "$sha" > "$extract/$TOOL_MARKER_NAME"; then
    err "failed to write tool state for $tool"
    return 1
  fi
  if ! mv "$extract" "$dir"; then
    err "failed to install $tool"
    return 1
  fi
  ensure_links "$tool" "$version"
}

install_deadcode() {
  local scratch="$1"
  local version layout bin_rel dir provenance go_bin extract gobin

  version="$(tool_version deadcode)"
  layout="$(tool_layout deadcode)"
  bin_rel="${layout#*|}"
  dir="$TOOLS_TREE/deadcode-$version"
  provenance="$(tool_provenance deadcode)"
  if ! go_bin="$(resolve_go_bin)"; then
    err 'pinned Go is not prepared for deadcode'
    return 1
  fi
  if [[ ! -f "$go_bin" || ! -x "$go_bin" ]]; then
    err 'pinned Go is not prepared for deadcode'
    return 1
  fi
  if ! go_state_ready; then
    err 'owned Go telemetry off state is not ready for deadcode'
    return 1
  fi
  extract="$scratch/extract-deadcode"
  gobin="$scratch/gobin-deadcode"
  if ! mkdir -p "$extract" "$gobin"; then
    err 'failed to create deadcode build scratch'
    return 1
  fi
  printf 'build    %-14s %s\n' "deadcode" "$version"
  if ! go_state_install "$go_bin" "$gobin" install "$DEADCODE_PACKAGE@$DEADCODE_MODULE_VERSION"; then
    err 'deadcode source build failed'
    return 1
  fi
  if [[ ! -f "$gobin/deadcode" || ! -x "$gobin/deadcode" ]]; then
    err 'deadcode source build produced no binary'
    return 1
  fi
  if ! mv "$gobin/deadcode" "$extract/$bin_rel"; then
    err 'failed to stage deadcode binary'
    return 1
  fi
  if ! verify_tool deadcode "$extract/$bin_rel"; then
    err 'built deadcode does not match pinned identity'
    return 1
  fi
  if ! printf '%s %s %s\n' "$version" "$HOST_ID" "$provenance" > "$extract/$TOOL_MARKER_NAME"; then
    err 'failed to write tool state for deadcode'
    return 1
  fi
  if ! mv "$extract" "$dir"; then
    err 'failed to install deadcode'
    return 1
  fi
  ensure_links deadcode "$version"
}

bootstrap_go_state() {
  local candidate=""

  if go_state_ready; then
    return 0
  fi
  if candidate="$(resolve_go_bin 2>/dev/null)" && [[ -n "$candidate" ]]; then
    if [[ "$candidate" == "$TOOLS_TREE/go-$GO_VERSION/bin/go" ]]; then
      prepare_go_state "$candidate"
      return $?
    fi
    GO_STATE_BOOTSTRAP_ATTEMPTED=1
    if ! prepare_go_state "$candidate" 2>/dev/null; then
      return 0
    fi
  fi
  return 0
}

run_install() {
  local plan="" tool status detail version prepared="" needs_write=0 needs_state=0

  if ! plan="$(plan_tools)"; then
    err 'incompatible .tools state. No changes were made.'
    return 1
  fi
  while IFS='|' read -r tool status detail; do
    if [[ -z "$tool" ]]; then
      continue
    fi
    case "$status" in
      missing|repair) needs_write=1 ;;
      state) needs_state=1 ;;
    esac
  done <<< "$plan"
  if [[ "$needs_state" -eq 1 ]]; then
    if ! bootstrap_go_state; then
      return 1
    fi
    if ! plan="$(plan_tools)"; then
      err 'incompatible .tools state.'
      return 1
    fi
    needs_write=0
    while IFS='|' read -r tool status detail; do
      if [[ -z "$tool" ]]; then
        continue
      fi
      case "$status" in
        missing|repair) needs_write=1 ;;
        state)
          err 'owned Go telemetry off state could not be prepared'
          return 1
          ;;
      esac
    done <<< "$plan"
  fi
  if [[ "$needs_write" -eq 0 ]]; then
    while IFS='|' read -r tool status detail; do
      if [[ -z "$tool" ]]; then
        continue
      fi
      version="$(tool_version "$tool")"
      prepared="${prepared:+$prepared, }$tool"
      printf 'ready    %-14s %s (%s)\n' "$tool" "$version" "$detail"
    done <<< "$plan"
    printf 'All pinned tools ready: %s\n' "$prepared"
    return 0
  fi
  mkdir -p "$TOOLS_DIR" "$TOOLS_TREE" "$TOOLS_BIN"
  trap cleanup EXIT
  SCRATCH="$(mktemp -d "$TOOLS_DIR/.scratch.XXXXXX")"
  while IFS='|' read -r tool status detail; do
    if [[ -z "$tool" ]]; then
      continue
    fi
    version="$(tool_version "$tool")"
    case "$status" in
      ready|external)
        prepared="${prepared:+$prepared, }$tool"
        printf 'ready    %-14s %s (%s)\n' "$tool" "$version" "$detail"
        ;;
      repair)
        if ensure_links "$tool" "$version"; then
          prepared="${prepared:+$prepared, }$tool"
          printf 'relinked %-14s %s\n' "$tool" "$version"
        else
          report_failure "$tool" "$prepared"
          return 1
        fi
        ;;
      missing)
        if [[ "$tool" == "deadcode" ]]; then
          if ( set -euo pipefail; install_deadcode "$SCRATCH" ); then
            prepared="${prepared:+$prepared, }$tool"
            printf 'installed %-13s %s\n' "$tool" "$version"
          else
            report_failure "$tool" "$prepared"
            return 1
          fi
        else
          if ( set -euo pipefail; install_tool "$tool" "$SCRATCH" ); then
            prepared="${prepared:+$prepared, }$tool"
            printf 'installed %-13s %s\n' "$tool" "$version"
          else
            report_failure "$tool" "$prepared"
            return 1
          fi
        fi
        ;;
    esac
  done <<< "$plan"
  printf 'All pinned tools ready: %s\n' "$prepared"
}

# ---------------------------------------------------------------------------
# Option parsing
# ---------------------------------------------------------------------------

parse_options() {
  local requested=""

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --check|--install)
        requested="${1#--}"
        if [[ -n "$MODE" && "$MODE" != "$requested" ]]; then
          err '--check and --install are mutually exclusive'
          exit 2
        fi
        MODE="$requested"
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        err "unknown option: $1"
        usage >&2
        exit 2
        ;;
    esac
    shift
  done
  if [[ -z "$MODE" ]]; then
    MODE="check"
  fi
}

# ---------------------------------------------------------------------------
# Execution
# ---------------------------------------------------------------------------

parse_options "$@"
check_host_prerequisites
preflight_host
check_tools_root
if [[ "$MODE" == "install" ]]; then
  run_install
else
  run_check
fi
