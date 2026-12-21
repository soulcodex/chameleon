#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="${BASH_SOURCE[0]%/*}"
if [[ "$SCRIPT_DIR" == "${BASH_SOURCE[0]}" ]]; then
  SCRIPT_DIR="."
fi
SCRIPT_DIR="$(cd "$SCRIPT_DIR" && pwd)"
ROOT_DIR="$(cd "$SCRIPT_DIR/../.." && pwd)"
readonly SCRIPT_DIR ROOT_DIR

readonly GO_VERSION="1.27.5"
readonly DEADCODE_MODULE="golang.org/x/tools"
readonly DEADCODE_MODULE_VERSION="v0.54.0"
readonly DEADCODE_MODULE_SUM="h1:tT+OZzQ57B3lzu8qJEP7Wuw9EENlPGHJp/r5wQk2JYY="
readonly DEADCODE_BIN="$ROOT_DIR/.tools/bin/deadcode"
readonly GO_STATE_DIR="$ROOT_DIR/.tools/go-state"
readonly MODULE_CACHE="$ROOT_DIR/.tools/go-test/gomodcache"
readonly TARGETS=(darwin-amd64 darwin-arm64 linux-amd64 linux-arm64)
readonly FILTER='^github\.com/soulcodex/chameleon(/|$)'
readonly FORMAT='{{range .Funcs}}{{printf "%s:%d:%d: %s.%s\n" .Position.File .Position.Line .Position.Col $.Path .Name}}{{end}}'

fail() {
  printf 'deadcode gate: %s\n' "$*" >&2
  exit 1
}

if [[ ! -d "$ROOT_DIR" ]]; then
  fail "repository root is unavailable: $ROOT_DIR"
fi
cd "$ROOT_DIR"

host_os="$(uname -s)"
host_arch="$(uname -m)"
case "$host_os:$host_arch" in
  Darwin:arm64)
    mode_rel="home/Library/Application Support/go/telemetry/mode"
    host_goos="darwin"
    host_goarch="arm64"
    ;;
  Darwin:x86_64)
    mode_rel="home/Library/Application Support/go/telemetry/mode"
    host_goos="darwin"
    host_goarch="amd64"
    ;;
  Linux:aarch64|Linux:arm64)
    mode_rel="xdg-config/go/telemetry/mode"
    host_goos="linux"
    host_goarch="arm64"
    ;;
  Linux:x86_64)
    mode_rel="xdg-config/go/telemetry/mode"
    host_goos="linux"
    host_goarch="amd64"
    ;;
  *)
    fail "unsupported host: $host_os/$host_arch"
    ;;
esac
readonly mode_file="$GO_STATE_DIR/$mode_rel"

if [[ -L "$GO_STATE_DIR" || ! -d "$GO_STATE_DIR" ]]; then
  fail "owned Go state is missing: $GO_STATE_DIR"
fi
for state_sub in home xdg-config xdg-cache xdg-data xdg-state gopath gocache gomodcache tmp; do
  if [[ -L "$GO_STATE_DIR/$state_sub" || ! -d "$GO_STATE_DIR/$state_sub" ]]; then
    fail "owned Go state is incomplete: $GO_STATE_DIR/$state_sub"
  fi
done
if [[ -L "$mode_file" || ! -f "$mode_file" || ! -r "$mode_file" ]]; then
  fail "owned Go telemetry off mode is missing: $mode_file"
fi
mode_content="$(cat "$mode_file" 2>/dev/null)" || fail "cannot read telemetry mode: $mode_file"
if [[ ! "$mode_content" =~ ^off(\ [0-9]{4}-[0-9]{2}-[0-9]{2})?$ ]]; then
  fail "owned Go telemetry mode is not off: $mode_file ($mode_content)"
fi
if [[ ! -d "$MODULE_CACHE" ]]; then
  fail "prepared public module cache is missing: $MODULE_CACHE"
fi
if [[ ! -x "$DEADCODE_BIN" ]]; then
  fail "prepared deadcode is missing or not executable: $DEADCODE_BIN"
fi

PATH="$ROOT_DIR/.tools/bin:$PATH"
export PATH
if ! GO_BIN="$(command -v go)"; then
  fail "prepared Go $GO_VERSION is missing from PATH"
fi
case "$GO_BIN" in
  */*) GO_DIR="${GO_BIN%/*}" ;;
  *) GO_DIR="." ;;
esac

GATE_ENV=(
  env -i
  "PATH=$GO_DIR:$ROOT_DIR/.tools/bin:/usr/bin:/bin"
  "HOME=$GO_STATE_DIR/home"
  "XDG_CONFIG_HOME=$GO_STATE_DIR/xdg-config"
  "XDG_CACHE_HOME=$GO_STATE_DIR/xdg-cache"
  "XDG_DATA_HOME=$GO_STATE_DIR/xdg-data"
  "XDG_STATE_HOME=$GO_STATE_DIR/xdg-state"
  "TMPDIR=$GO_STATE_DIR/tmp"
  "GOPATH=$GO_STATE_DIR/gopath"
  "GOCACHE=$GO_STATE_DIR/gocache"
  "GOMODCACHE=$MODULE_CACHE"
  "GOTMPDIR=$GO_STATE_DIR/tmp"
  GOENV=off
  GOTOOLCHAIN=local
  GOWORK=off
  GO111MODULE=on
  CGO_ENABLED=0
  GOPROXY=off
  GOSUMDB=off
  'GOFLAGS=-mod=readonly -buildvcs=false'
  LC_ALL=C
)

go_version="$("${GATE_ENV[@]}" "$GO_BIN" version 2>&1)" || fail "failed to run prepared Go"
if [[ "$go_version" != "go version go${GO_VERSION} "* ]]; then
  fail "prepared Go is not go${GO_VERSION}: $go_version"
fi
identity="$("${GATE_ENV[@]}" "$GO_BIN" version -m "$DEADCODE_BIN" 2>&1)" ||
  fail "failed to inspect deadcode identity"
if [[ "$identity" != *": go${GO_VERSION}"$'\n'* ]]; then
  fail "prepared deadcode was not built with go${GO_VERSION}: $DEADCODE_BIN"
fi
expected_line=$'\n\tpath\t'"golang.org/x/tools/cmd/deadcode"$'\n'
if [[ "$identity" != *"$expected_line"* ]]; then
  fail "prepared deadcode is not the pinned command: $DEADCODE_BIN"
fi
expected_line=$'\n\tmod\t'"$DEADCODE_MODULE"$'\t'"$DEADCODE_MODULE_VERSION"$'\t'"$DEADCODE_MODULE_SUM"$'\n'
if [[ "$identity" != *"$expected_line"* ]]; then
  fail "prepared deadcode module identity does not match: $DEADCODE_BIN"
fi
expected_line=$'\n\tbuild\tCGO_ENABLED=0\n'
if [[ "$identity" != *"$expected_line"* ]]; then
  fail "prepared deadcode was not built with CGO_ENABLED=0: $DEADCODE_BIN"
fi
expected_line=$'\n\tbuild\tGOOS='"$host_goos"$'\n'
if [[ "$identity" != *"$expected_line"* ]]; then
  fail "prepared deadcode GOOS does not match host: $DEADCODE_BIN"
fi
expected_line=$'\n\tbuild\tGOARCH='"$host_goarch"$'\n'
if [[ "$identity" != *"$expected_line"* ]]; then
  fail "prepared deadcode GOARCH does not match host: $DEADCODE_BIN"
fi

stdout_file="$(mktemp "$GO_STATE_DIR/tmp/deadcode.stdout.XXXXXX")" || fail "cannot create temporary report"
stderr_file="$(mktemp "$GO_STATE_DIR/tmp/deadcode.stderr.XXXXXX")" || {
  rm -f "$stdout_file"
  fail "cannot create temporary diagnostics"
}
trap 'rm -f "$stdout_file" "$stderr_file"' EXIT

failed=0
for target in "${TARGETS[@]}"; do
  goos="${target%-*}"
  goarch="${target#*-}"
  set +e
  "${GATE_ENV[@]}" GOOS="$goos" GOARCH="$goarch" \
    "$DEADCODE_BIN" -filter="$FILTER" -f="$FORMAT" ./... \
    >"$stdout_file" 2>"$stderr_file"
  status=$?
  set -e
  if [[ -s "$stderr_file" ]]; then
    printf 'deadcode target=%s/%s tool stderr:\n' "$goos" "$goarch" >&2
    cat "$stderr_file" >&2
  fi
  if [[ "$status" -ne 0 ]]; then
    printf 'deadcode target=%s/%s analyzer failed with exit status %d\n' \
      "$goos" "$goarch" "$status" >&2
    failed=1
  fi
  if [[ -s "$stdout_file" ]]; then
    printf 'deadcode target=%s/%s reported unreachable first-party functions:\n' \
      "$goos" "$goarch" >&2
    while IFS= read -r line || [[ -n "$line" ]]; do
      printf 'deadcode target=%s/%s: %s\n' "$goos" "$goarch" "$line" >&2
    done < "$stdout_file"
    failed=1
  fi
done
if [[ "$failed" -ne 0 ]]; then
  printf 'deadcode gate failed\n' >&2
  exit 1
fi
