#!/bin/sh
set -eu

# ---------------------------------------------------------------------------
# Configuration
# ---------------------------------------------------------------------------

DEFAULT_VERSION="v0.1.1" # x-release-please-version
EXPECTED_PRIMARY_FINGERPRINT="1781C33D55EEC979A3C5594E2F60D57F220DA3DC"
EXPECTED_SIGNING_SUBKEY_FINGERPRINT="30E189024E33B36CA07F2A1D7B89A1C55F72C69D"
EXPECTED_PUBLIC_KEY_SHA256="731c598b853e73a5c7f13d9e965f8f711717810d9aa648c7d65372f6fcc46c03"
REPOSITORY_URL="https://github.com/soulcodex/chameleon"
RAW_SOURCE_URL="https://raw.githubusercontent.com/soulcodex/chameleon"
MANIFEST_NAME="SHA256SUMS"
SIGNATURE_NAME="SHA256SUMS.sig"
PROJECT_NAME="chameleon"
BINARY_NAME="chameleon"
STATE_DIR_NAME=".chameleon-install"
LOCK_DIR_NAME=".chameleon-install.lock"
RECEIPT_FILE_NAME="receipt"
RECEIPT_FORMAT="chameleon-install-receipt-v1"
PREVIOUS_BINARY_NAME="previous"
PREVIOUS_RECEIPT_NAME="previous.receipt"
STAGE_PREFIX=".chameleon-stage.XXXXXX"
WORK_PREFIX="chameleon-install.XXXXXX"
GPG_HOME_PREFIX="chameleon-gpg.XXXXXX"
SHA256_DIGEST_LENGTH=64
INSTALL_BINARY_MODE="0755"
PRIVATE_DIR_MODE="0700"
RECEIPT_MODE="0600"

# ---------------------------------------------------------------------------
# Diagnostics
# ---------------------------------------------------------------------------

die() {
  printf 'install.sh: %s\n' "$*" >&2
  report_partial_state
  exit 1
}

usage_error() {
  printf 'install.sh: %s\n' "$*" >&2
  printf "Try 'install.sh --help' for usage.\n" >&2
  exit 2
}

unsupported_error() {
  printf 'install.sh: %s\n' "$*" >&2
  exit 2
}

report_partial_state() {
  if [ "${binary_committed:-0}" -eq 1 ] && [ "${receipt_committed:-0}" -eq 0 ]; then
    printf 'install.sh: the binary changed at %s but the receipt was not committed\n' \
      "${destination:-}" >&2
    if [ "${previous_committed:-0}" -eq 0 ]; then
      printf 'install.sh: no previous binary was retained\n' >&2
    fi
  fi
  if [ "${binary_committed:-0}" -eq 0 ] && [ "${mutation_started:-0}" -eq 1 ] \
    && [ "${mode:-}" != uninstall ]; then
    printf 'install.sh: the destination binary and receipt were not changed\n' >&2
  fi
  if [ "${previous_committed:-0}" -eq 1 ] || [ "${previous_receipt_committed:-0}" -eq 1 ]; then
    printf 'install.sh: retained previous location is %s (binary committed=%s, receipt committed=%s)\n' \
      "${state_dir:-}" "${previous_committed:-0}" "${previous_receipt_committed:-0}" >&2
  fi
  if [ "${removed_destination:-0}" -eq 1 ] || [ "${removed_receipt:-0}" -eq 1 ] || \
    [ "${removed_previous:-0}" -eq 1 ] || [ "${removed_previous_receipt:-0}" -eq 1 ]; then
    printf 'install.sh: uninstall removals: binary=%s receipt=%s previous=%s previous_receipt=%s\n' \
      "${removed_destination:-0}" "${removed_receipt:-0}" "${removed_previous:-0}" \
      "${removed_previous_receipt:-0}" >&2
  fi
  if [ "${mutation_started:-0}" -eq 1 ]; then
    printf 'install.sh: automatic rollback was not performed\n' >&2
  fi
}

# ---------------------------------------------------------------------------
# Help
# ---------------------------------------------------------------------------

usage() {
  cat <<EOF
Usage: install.sh [options]
       install.sh --uninstall [--bin-dir DIR]

Install, upgrade, or uninstall the ${PROJECT_NAME} CLI from a versioned GitHub release.

Options:
  --version vX.Y.Z     Release tag to install (default: ${DEFAULT_VERSION})
  --bin-dir DIR        Directory for the ${BINARY_NAME} binary (default: \$HOME/.local/bin)
  --strict-signature   Verify ${SIGNATURE_NAME} with the pinned release key
  --uninstall          Remove only an owned installation and its retained files
  -h, --help           Show this help

The default checks the selected archive against ${MANIFEST_NAME} from the same
release. That detects corruption, but checksums from the same source do not
authenticate the publisher.

--strict-signature fetches the tag-pinned release/public.asc, imports it into
an isolated temporary GnuPG home, verifies the detached signature, and then
verifies the selected archive. The pinned primary key fingerprint is:

  ${EXPECTED_PRIMARY_FINGERPRINT}

This script and that fingerprint are a trust root. They do not authenticate
themselves. Compare the fingerprint through an independent channel when that
matters.

Ownership is proved by the regular single-link binary and its receipt under
${STATE_DIR_NAME}. Upgrades retain the previous binary and receipt before
replacement. Uninstall is offline and removes only proved owned files. The
installer never uses sudo, edits shell startup files, changes harness or
editor configuration, or installs system packages.

Supported hosts: Darwin and Linux on amd64 and arm64.
EOF
}

# ---------------------------------------------------------------------------
# Option parsing
# ---------------------------------------------------------------------------

mode=install
version=$DEFAULT_VERSION
version_set=0
bin_dir=
bin_dir_set=0
strict_signature=0

parse_options() {
  while [ "$#" -gt 0 ]; do
    case $1 in
      --version)
        [ "$#" -ge 2 ] || usage_error "--version requires a value"
        version=$2
        version_set=1
        shift 2
        ;;
      --version=*)
        version=${1#*=}
        version_set=1
        shift
        ;;
      --bin-dir)
        [ "$#" -ge 2 ] || usage_error "--bin-dir requires a value"
        bin_dir=$2
        bin_dir_set=1
        shift 2
        ;;
      --bin-dir=*)
        bin_dir=${1#*=}
        bin_dir_set=1
        shift
        ;;
      --strict-signature)
        strict_signature=1
        shift
        ;;
      --uninstall)
        mode=uninstall
        shift
        ;;
      -h | --help)
        usage
        exit 0
        ;;
      --)
        shift
        [ "$#" -eq 0 ] || usage_error "unexpected argument: $1"
        ;;
      -*)
        usage_error "unknown option: $1"
        ;;
      *)
        usage_error "unexpected argument: $1"
        ;;
    esac
  done
}

validate_mode() {
  if [ "$mode" = uninstall ]; then
    [ "$version_set" -eq 0 ] || usage_error "--uninstall cannot be combined with --version"
    [ "$strict_signature" -eq 0 ] || usage_error "--uninstall cannot be combined with --strict-signature"
  fi
}

# ---------------------------------------------------------------------------
# Version and destination
# ---------------------------------------------------------------------------

is_decimal_component() {
  decimal_value=$1
  case $decimal_value in
    '' | *[!0-9]*) return 1 ;;
    0) return 0 ;;
    0*) return 1 ;;
    *) return 0 ;;
  esac
}

is_canonical_tag() {
  tag_value=$1
  case $tag_value in
    v*) ;;
    *) return 1 ;;
  esac
  tag_number=${tag_value#v}
  major=${tag_number%%.*}
  remainder=${tag_number#*.}
  [ "$remainder" != "$tag_number" ] || return 1
  minor=${remainder%%.*}
  patch=${remainder#*.}
  [ "$patch" != "$remainder" ] || return 1
  case $patch in
    *.*) return 1 ;;
  esac
  is_decimal_component "$major" || return 1
  is_decimal_component "$minor" || return 1
  is_decimal_component "$patch"
}

validate_version() {
  is_canonical_tag "$version" || usage_error "version must be a vX.Y.Z release tag: $version"
  version_number=${version#v}
}

contains_control_chars() {
  checked_value=$1
  stripped_value=$(printf '%s' "$checked_value" | LC_ALL=C tr -d '\000-\037\177')
  [ "$stripped_value" != "$checked_value" ]
}

validate_bin_dir_value() {
  [ -n "$bin_dir" ] || usage_error "--bin-dir must not be empty"
  if contains_control_chars "$bin_dir"; then
    usage_error "bin directory must not contain newline or control characters"
  fi
  case "/$bin_dir/" in
    *"/./"* | *"/../"*) usage_error "bin directory must not contain dot or traversal components: $bin_dir" ;;
  esac
}

canonical_directory() {
  canonical_target=$1
  canonical_suffix=
  while [ -n "$canonical_target" ] && [ "$canonical_target" != "/" ]; do
    case $canonical_target in
      */) canonical_target=${canonical_target%/} ;;
      *) break ;;
    esac
  done
  while [ -n "$canonical_target" ] && [ ! -d "$canonical_target" ]; do
    canonical_component=${canonical_target##*/}
    [ -n "$canonical_component" ] || return 1
    canonical_suffix=/$canonical_component$canonical_suffix
    canonical_parent=${canonical_target%/*}
    if [ "$canonical_parent" = "$canonical_target" ]; then
      canonical_target=
    elif [ -z "$canonical_parent" ]; then
      case $canonical_target in
        /*) canonical_target=/ ;;
        *) canonical_target= ;;
      esac
    else
      canonical_target=$canonical_parent
    fi
  done
  [ -n "$canonical_target" ] || canonical_target=.
  canonical_resolved=$(cd -P "$canonical_target" 2>/dev/null && pwd -P) || return 1
  if [ "$canonical_resolved" = "/" ]; then
    printf '/%s\n' "${canonical_suffix#/}"
  else
    printf '%s%s\n' "$canonical_resolved" "$canonical_suffix"
  fi
}

resolve_bin_dir() {
  if [ "$bin_dir_set" -eq 0 ]; then
    [ -n "${HOME:-}" ] || die "HOME is not set. Pass --bin-dir"
    bin_dir=$HOME/.local/bin
  fi
  validate_bin_dir_value
  canonical_bin_dir=$(canonical_directory "$bin_dir") || die "cannot resolve the bin directory: $bin_dir"
  case $canonical_bin_dir in
    */Cellar | */Cellar/*) die "refusing to write into the Homebrew Cellar layout: $canonical_bin_dir" ;;
  esac
  bin_dir=$canonical_bin_dir
}

set_install_paths() {
  destination=$bin_dir/$BINARY_NAME
  state_dir=$bin_dir/$STATE_DIR_NAME
  lock_dir=$bin_dir/$LOCK_DIR_NAME
  receipt_path=$state_dir/$RECEIPT_FILE_NAME
  previous_path=$state_dir/$PREVIOUS_BINARY_NAME
  previous_receipt_path=$state_dir/$PREVIOUS_RECEIPT_NAME
}

check_bin_dir_access() {
  if [ -e "$bin_dir" ] || [ -L "$bin_dir" ]; then
    [ -d "$bin_dir" ] && [ ! -L "$bin_dir" ] || die "bin directory is not a real directory: $bin_dir"
    [ -w "$bin_dir" ] && [ -x "$bin_dir" ] || die "bin directory is not writable by this user: $bin_dir"
    return 0
  fi
  access_path=$bin_dir
  while [ ! -d "$access_path" ]; do
    if [ -e "$access_path" ] || [ -L "$access_path" ]; then
      die "bin directory path contains a non-directory entry: $access_path"
    fi
    access_parent=${access_path%/*}
    if [ "$access_parent" = "$access_path" ]; then
      access_path=.
      break
    fi
    if [ -z "$access_parent" ]; then
      access_path=/
      break
    fi
    access_path=$access_parent
  done
  [ -d "$access_path" ] && [ -w "$access_path" ] && [ -x "$access_path" ] \
    || die "bin directory cannot be created by this user: $bin_dir"
}

ensure_bin_dir() {
  mkdir -p "$bin_dir" || die "cannot create the bin directory: $bin_dir"
  [ -d "$bin_dir" ] && [ ! -L "$bin_dir" ] || die "bin directory is not a real directory: $bin_dir"
  [ -w "$bin_dir" ] && [ -x "$bin_dir" ] || die "bin directory is not writable by this user: $bin_dir"
}

# ---------------------------------------------------------------------------
# Host platform
# ---------------------------------------------------------------------------

select_platform() {
  uname_system=$(uname -s 2>/dev/null) || unsupported_error "cannot determine the operating system with uname"
  uname_machine=$(uname -m 2>/dev/null) || unsupported_error "cannot determine the architecture with uname"

  case $uname_system in
    Darwin) target_os=darwin ;;
    Linux) target_os=linux ;;
    *) unsupported_error "unsupported operating system: $uname_system (supported: Darwin, Linux)" ;;
  esac

  case $uname_machine in
    x86_64 | amd64) target_arch=amd64 ;;
    arm64 | aarch64) target_arch=arm64 ;;
    *) unsupported_error "unsupported architecture: $uname_machine (supported: x86_64, amd64, arm64, aarch64)" ;;
  esac
}

# ---------------------------------------------------------------------------
# Release archive names
# ---------------------------------------------------------------------------

set_archive_names() {
  archive_name="${PROJECT_NAME}_${version_number}_${target_os}_${target_arch}.tar.gz"
  expected_names="${PROJECT_NAME}_${version_number}_darwin_amd64.tar.gz|"
  expected_names="${expected_names}${PROJECT_NAME}_${version_number}_darwin_arm64.tar.gz|"
  expected_names="${expected_names}${PROJECT_NAME}_${version_number}_linux_amd64.tar.gz|"
  expected_names="${expected_names}${PROJECT_NAME}_${version_number}_linux_arm64.tar.gz"
}

# ---------------------------------------------------------------------------
# Required tools
# ---------------------------------------------------------------------------

require_sha256_tool() {
  if ! command -v sha256sum >/dev/null 2>&1 \
    && ! command -v shasum >/dev/null 2>&1 \
    && ! command -v openssl >/dev/null 2>&1; then
    die "no SHA-256 tool found. Install sha256sum, shasum, or openssl"
  fi
}

require_common_tools() {
  for required_tool in awk tr wc stat rm rmdir mkdir; do
    command -v "$required_tool" >/dev/null 2>&1 || die "$required_tool is required"
  done
  require_sha256_tool
}

require_install_tools() {
  require_common_tools
  for required_tool in curl tar mktemp cp mv chmod uname; do
    command -v "$required_tool" >/dev/null 2>&1 || die "$required_tool is required"
  done
  if [ "$strict_signature" -eq 1 ]; then
    command -v gpg >/dev/null 2>&1 || die "gpg is required for --strict-signature"
  fi
}

# ---------------------------------------------------------------------------
# Temporary state and cleanup
# ---------------------------------------------------------------------------

initialize_runtime() {
  work_dir=
  stage_dir=
  gpg_home=
  lock_created=0
  state_dir_created=0
  mutation_started=0
  binary_committed=0
  receipt_committed=0
  previous_committed=0
  previous_receipt_committed=0
  removed_destination=0
  removed_receipt=0
  removed_previous=0
  removed_previous_receipt=0
  trap cleanup 0
  trap handle_signal 1 2 3 15
}

cleanup() {
  if [ -n "${gpg_home:-}" ] && [ -d "$gpg_home" ]; then
    if command -v gpgconf >/dev/null 2>&1; then
      gpgconf --homedir "$gpg_home" --kill all >/dev/null 2>&1 || :
    fi
    rm -rf "$gpg_home" 2>/dev/null || :
  fi
  if [ -n "${stage_dir:-}" ] && [ -d "$stage_dir" ]; then
    rm -rf "$stage_dir" 2>/dev/null || :
  fi
  if [ -n "${work_dir:-}" ] && [ -d "$work_dir" ]; then
    rm -rf "$work_dir" 2>/dev/null || :
  fi
  if [ "${state_dir_created:-0}" -eq 1 ] && [ "${binary_committed:-0}" -eq 0 ] \
    && [ -n "${state_dir:-}" ] && [ -d "$state_dir" ]; then
    rmdir "$state_dir" 2>/dev/null || :
  fi
  if [ "${lock_created:-0}" -eq 1 ] && [ -n "${lock_dir:-}" ] && [ -d "$lock_dir" ]; then
    rmdir "$lock_dir" 2>/dev/null || :
  fi
  return 0
}

handle_signal() {
  printf 'install.sh: interrupted\n' >&2
  report_partial_state
  cleanup
  exit 1
}

# ---------------------------------------------------------------------------
# Downloads and checksums
# ---------------------------------------------------------------------------

fetch() {
  fetch_url=$1
  fetch_path=$2
  if ! curl -q --fail --silent --show-error --location \
    --proto '=https' --proto-redir '=https' \
    --output "$fetch_path" "$fetch_url"; then
    die "download failed: $fetch_url"
  fi
  [ -f "$fetch_path" ] && [ ! -L "$fetch_path" ] \
    || die "download did not create a regular file: $fetch_url"
}

sha256_file() {
  sha256_path=$1
  if command -v sha256sum >/dev/null 2>&1; then
    sha256_output=$(LC_ALL=C sha256sum "$sha256_path") || die "sha256sum failed for $sha256_path"
    sha256_digest=${sha256_output%% *}
  elif command -v shasum >/dev/null 2>&1; then
    sha256_output=$(LC_ALL=C shasum -a 256 "$sha256_path") || die "shasum failed for $sha256_path"
    sha256_digest=${sha256_output%% *}
  elif command -v openssl >/dev/null 2>&1; then
    sha256_output=$(LC_ALL=C openssl dgst -sha256 "$sha256_path") || die "openssl failed for $sha256_path"
    sha256_digest=${sha256_output##* }
  else
    die "no SHA-256 tool found. Install sha256sum, shasum, or openssl"
  fi
  case $sha256_digest in
    *[!0-9a-f]*) die "SHA-256 tool returned an unexpected digest for $sha256_path" ;;
  esac
  [ "${#sha256_digest}" -eq "$SHA256_DIGEST_LENGTH" ] \
    || die "SHA-256 tool returned an unexpected digest for $sha256_path"
  printf '%s\n' "$sha256_digest"
}

validate_manifest() {
  checksum_file=$1
  checksum_expected_names=$2
  checksum_selected_name=$3
  [ -f "$checksum_file" ] && [ ! -L "$checksum_file" ] \
    || die "checksum manifest is missing or not a regular file"

  checksum_bytes=$(wc -c <"$checksum_file" | tr -d ' ')
  checksum_text_bytes=$(LC_ALL=C tr -d '\000' <"$checksum_file" | wc -c | tr -d ' ')
  [ "$checksum_bytes" -eq "$checksum_text_bytes" ] || die "checksum manifest contains a NUL byte"

  checksum_digest=$(LC_ALL=C awk -F '  ' \
    -v expected_names="$checksum_expected_names" \
    -v selected_name="$checksum_selected_name" \
    -v digest_length="$SHA256_DIGEST_LENGTH" '
    BEGIN {
      expected_count = split(expected_names, names, "|")
    }
    {
      if (NF != 2 || length($1) != digest_length || $1 !~ /^[0-9a-f]+$/) {
        bad = 1
        next
      }
      records++
      matched = 0
      for (i = 1; i <= expected_count; i++) {
        if ($2 == names[i]) {
          counts[i]++
          matched = 1
        }
      }
      if (!matched) {
        unexpected = 1
      }
      if ($2 == selected_name) {
        digest = $1
      }
    }
    END {
      if (bad || unexpected || records != expected_count) {
        exit 1
      }
      for (i = 1; i <= expected_count; i++) {
        if (counts[i] != 1) {
          exit 1
        }
      }
      if (digest == "") {
        exit 1
      }
      print digest
    }
  ' "$checksum_file") \
    || die "checksum manifest must contain exactly one valid entry for each expected archive"

  case $checksum_digest in
    *[!0-9a-f]*) die "checksum manifest contains an unexpected digest" ;;
  esac
  [ "${#checksum_digest}" -eq "$SHA256_DIGEST_LENGTH" ] \
    || die "checksum manifest contains an unexpected digest"
  printf '%s\n' "$checksum_digest"
}

# ---------------------------------------------------------------------------
# Optional signature verification
# ---------------------------------------------------------------------------

gpg_run() {
  LC_ALL=C gpg --no-options --homedir "$gpg_home" --batch --no-tty \
    --no-autostart --no-auto-key-retrieve --auto-key-locate clear "$@"
}

verify_public_key_binding() {
  if ! gpg_run --with-colons --check-sigs "$EXPECTED_PRIMARY_FINGERPRINT" \
    >"$work_dir/gpg-keys.txt" 2>"$work_dir/gpg-keys.err"; then
    die "release public key is not the expected key"
  fi

  if ! LC_ALL=C awk -F: \
    -v primary="$EXPECTED_PRIMARY_FINGERPRINT" \
    -v subkey="$EXPECTED_SIGNING_SUBKEY_FINGERPRINT" '
      $1 == "pub" || $1 == "sub" {
        kind = $1
        capabilities = $12
        next
      }
      $1 == "fpr" {
        fingerprint = toupper($10)
        if (kind == "pub" && fingerprint == primary) {
          primaries++
        } else if (kind == "sub" && fingerprint == subkey) {
          subkeys++
          subkey_capabilities = capabilities
        }
        next
      }
      $1 == "sig" {
        if ($2 == "!") {
          for (i = 1; i <= NF; i++) {
            if (toupper($i) == primary) {
              if (kind == "pub") {
                self_signed = 1
              } else if (kind == "sub") {
                bound = 1
              }
            }
          }
        }
        next
      }
      END {
        if (primaries != 1 || subkeys != 1) {
          exit 1
        }
        if (index(subkey_capabilities, "s") == 0) {
          exit 1
        }
        if (!self_signed || !bound) {
          exit 1
        }
      }
    ' "$work_dir/gpg-keys.txt"; then
    die "release public key does not contain the expected primary key and bound signing subkey"
  fi
}

verify_gpg_status() {
  status_signature=$1
  status_manifest=$2
  status_file=$work_dir/gpg-status.txt

  if gpg_run --status-fd 1 --verify "$status_signature" "$status_manifest" \
    >"$status_file" 2>"$work_dir/gpg-verify.err"; then
    gpg_verify_exit=0
  else
    gpg_verify_exit=$?
  fi

  [ -s "$status_file" ] || die "GPG did not report a signature status"

  if ! LC_ALL=C awk \
    -v primary="$EXPECTED_PRIMARY_FINGERPRINT" \
    -v subkey="$EXPECTED_SIGNING_SUBKEY_FINGERPRINT" '
      $1 != "[GNUPG:]" {
        next
      }
      $2 ~ /^(BADSIG|ERRSIG|EXPSIG|EXPKEYSIG|REVKEYSIG|NO_PUBKEY|FAILURE)$/ {
        bad = 1
      }
      $2 == "VALIDSIG" {
        valid++
        if (toupper($3) != subkey) {
          bad_subkey = 1
        }
        if (toupper($NF) != primary) {
          bad_primary = 1
        }
        if (NF < 12) {
          short_status = 1
        }
      }
      END {
        if (bad || short_status || valid != 1 || bad_subkey || bad_primary) {
          exit 1
        }
      }
    ' "$status_file"; then
    die "GPG did not report exactly one valid signature from the pinned release key"
  fi

  [ "$gpg_verify_exit" -eq 0 ] || die "GPG rejected the checksum signature"
}

ensure_release_trust() {
  [ -z "${gpg_home:-}" ] || return 0

  public_key_path=$work_dir/public.asc
  fetch "$RAW_SOURCE_URL/$version/release/public.asc" "$public_key_path"

  public_key_digest=$(sha256_file "$public_key_path") || exit 1
  [ "$public_key_digest" = "$EXPECTED_PUBLIC_KEY_SHA256" ] \
    || die "release public certificate does not match the pinned digest"

  gpg_home=$(mktemp -d "/tmp/$GPG_HOME_PREFIX") \
    || die "cannot create the isolated GnuPG home"
  chmod 0700 "$gpg_home" || die "cannot secure the isolated GnuPG home"
  unset GPG_AGENT_INFO
  GNUPGHOME=$gpg_home
  export GNUPGHOME

  if ! gpg_run --import "$public_key_path" >/dev/null 2>"$work_dir/gpg-import.err"; then
    die "cannot import the release public certificate"
  fi

  verify_public_key_binding
}

verify_signature() {
  manifest_path=$1
  signature_name=$2

  ensure_release_trust
  signature_path=$work_dir/$signature_name
  fetch "$REPOSITORY_URL/releases/download/$version/$signature_name" "$signature_path"
  verify_gpg_status "$signature_path" "$manifest_path"
}

# ---------------------------------------------------------------------------
# Archive validation and extraction
# ---------------------------------------------------------------------------

validate_archive_listing() {
  archive_path=$1
  if ! archive_listing=$(LC_ALL=C tar -tzf "$archive_path" 2>"$work_dir/tar-list.err"); then
    die "cannot read the release archive"
  fi
  [ -n "$archive_listing" ] || die "release archive is empty"
  if ! printf '%s\n' "$archive_listing" | LC_ALL=C awk -v binary="$BINARY_NAME" '
    {
      name = $0
      if (name == "" || name ~ /^\// || name ~ /\/\// || name ~ /\/$/ \
          || name ~ /(^|\/)\.\.?(\/|$)/ || name !~ /^[A-Za-z0-9_.+@\/-]+$/) {
        bad = 1
        next
      }
      if (name in seen) {
        duplicate = 1
        next
      }
      seen[name] = 1
      if (name == binary) {
        count++
      } else if (name ~ /(^|\/)chameleon$/) {
        alias = 1
      }
    }
    END {
      if (bad || duplicate || alias || count != 1) {
        exit 1
      }
    }
  '; then
    die "release archive contains duplicate, alias, or unsafe member names"
  fi
}

validate_archive_details() {
  archive_path=$1
  if ! archive_details=$(LC_ALL=C tar -tvzf "$archive_path" 2>"$work_dir/tar-detail.err"); then
    die "cannot read the release archive"
  fi
  if ! printf '%s\n' "$archive_details" | LC_ALL=C awk '
    {
      if (substr($0, 1, 1) != "-" || $0 ~ / link to / || $0 ~ / -> /) {
        bad = 1
      }
    }
    END {
      if (bad) {
        exit 1
      }
    }
  '; then
    die "release archive contains a link or non-regular member"
  fi
}

extract_binary() {
  archive_path=$1
  extract_dir=$work_dir/extract
  mkdir "$extract_dir" || die "cannot create the extraction directory"

  validate_archive_listing "$archive_path"
  validate_archive_details "$archive_path"

  if ! LC_ALL=C tar -xzf "$archive_path" -C "$extract_dir" "$BINARY_NAME" \
    >/dev/null 2>"$work_dir/tar-extract.err"; then
    die "cannot extract $BINARY_NAME from the release archive"
  fi
  extracted_binary=$extract_dir/$BINARY_NAME
  is_single_link_regular_file "$extracted_binary" \
    || die "release archive $BINARY_NAME entry is not a regular single-link file"
  [ -s "$extracted_binary" ] || die "release archive $BINARY_NAME entry is empty"
}

# ---------------------------------------------------------------------------
# Ownership and state
# ---------------------------------------------------------------------------

is_single_link_regular_file() {
  inspected_path=$1
  [ -f "$inspected_path" ] && [ ! -L "$inspected_path" ] || return 1
  inspected_links=$(stat -c '%h' "$inspected_path" 2>/dev/null) || {
    inspected_links=$(stat -f '%l' "$inspected_path" 2>/dev/null) || return 1
  }
  [ "$inspected_links" -eq 1 ]
}

parse_receipt_file() {
  receipt_input=$1
  is_single_link_regular_file "$receipt_input" || return 1
  receipt_bytes=$(wc -c <"$receipt_input" | tr -d ' ')
  receipt_text_bytes=$(LC_ALL=C tr -d '\000' <"$receipt_input" | wc -c | tr -d ' ')
  [ "$receipt_bytes" -eq "$receipt_text_bytes" ] || return 1
  parsed_receipt=$(LC_ALL=C awk \
    -v format="$RECEIPT_FORMAT" \
    -v digest_length="$SHA256_DIGEST_LENGTH" '
    NR == 1 {
      if ($0 != "format=" format) {
        bad = 1
      }
      next
    }
    NR == 2 {
      if (substr($0, 1, 8) != "version=") {
        bad = 1
      } else {
        version = substr($0, 9)
      }
      next
    }
    NR == 3 {
      if (substr($0, 1, 7) != "sha256=") {
        bad = 1
      } else {
        sha = substr($0, 8)
      }
      next
    }
    {
      bad = 1
    }
    END {
      if (bad || NR != 3 || version == "" || sha == "") {
        exit 1
      }
      if (length(sha) != digest_length || sha !~ /^[0-9a-f]+$/) {
        exit 1
      }
      print version
      print sha
    }
  ' "$receipt_input") || return 1
  parsed_receipt_version=${parsed_receipt%%'
'*}
  parsed_receipt_sha=${parsed_receipt#*
}
  is_canonical_tag "$parsed_receipt_version" || return 1
  receipt_version=$parsed_receipt_version
  receipt_sha=$parsed_receipt_sha
}

validate_owned_install() {
  [ -d "$state_dir" ] && [ ! -L "$state_dir" ] \
    || die "installer state is missing or not an owned directory: $state_dir"
  is_single_link_regular_file "$destination" \
    || die "destination is not an owned regular single-link file: $destination"
  is_single_link_regular_file "$receipt_path" \
    || die "installer receipt is missing or not an owned regular file: $receipt_path"
  parse_receipt_file "$receipt_path" || die "installer receipt is invalid or modified: $receipt_path"
  current_receipt_version=$receipt_version
  current_receipt_sha=$receipt_sha
  current_binary_digest=$(sha256_file "$destination") || exit 1
  [ "$current_receipt_sha" = "$current_binary_digest" ] \
    || die "installed binary and receipt do not agree; refusing to mutate: $destination"
}

validate_retained_pair_for_upgrade() {
  previous_exists=0
  previous_receipt_exists=0
  if [ -e "$previous_path" ] || [ -L "$previous_path" ]; then
    previous_exists=1
  fi
  if [ -e "$previous_receipt_path" ] || [ -L "$previous_receipt_path" ]; then
    previous_receipt_exists=1
  fi
  if [ "$previous_exists" -eq 0 ] && [ "$previous_receipt_exists" -eq 0 ]; then
    return 0
  fi
  [ "$previous_exists" -eq 1 ] && [ "$previous_receipt_exists" -eq 1 ] \
    || die "retained installer state is incomplete or unknown: $state_dir"
  is_single_link_regular_file "$previous_path" \
    || die "retained previous binary is not an owned regular single-link file: $previous_path"
  is_single_link_regular_file "$previous_receipt_path" \
    || die "retained previous receipt is not an owned regular single-link file: $previous_receipt_path"
  parse_receipt_file "$previous_receipt_path" \
    || die "retained previous receipt is invalid or modified: $previous_receipt_path"
  retained_receipt_sha=$receipt_sha
  retained_binary_digest=$(sha256_file "$previous_path") || exit 1
  [ "$retained_receipt_sha" = "$retained_binary_digest" ] \
    || die "retained previous binary and receipt do not agree: $state_dir"
  receipt_version=$current_receipt_version
  receipt_sha=$current_receipt_sha
}

# ---------------------------------------------------------------------------
# Staging and commit
# ---------------------------------------------------------------------------

acquire_lock() {
  if mkdir "$lock_dir" 2>/dev/null; then
    lock_created=1
    chmod "$PRIVATE_DIR_MODE" "$lock_dir" || die "cannot secure the installer lock directory: $lock_dir"
  else
    die "installer lock already exists or cannot be created: $lock_dir"
  fi
}

determine_install_action() {
  no_op=0
  upgrade=0
  if [ -e "$destination" ] || [ -L "$destination" ] || [ -e "$state_dir" ] || [ -L "$state_dir" ]; then
    validate_owned_install
    if [ "$current_receipt_version" = "$version" ] \
      && [ "$current_receipt_sha" = "$new_binary_digest" ]; then
      no_op=1
    else
      upgrade=1
    fi
  fi
}

create_state_dir() {
  mkdir "$state_dir" || die "cannot create installer state directory: $state_dir"
  state_dir_created=1
  chmod "$PRIVATE_DIR_MODE" "$state_dir" || die "cannot secure installer state directory: $state_dir"
}

create_stage_dir() {
  stage_dir=$(mktemp -d "$bin_dir/$STAGE_PREFIX") \
    || die "cannot create a staging directory in $bin_dir"
  chmod "$PRIVATE_DIR_MODE" "$stage_dir" || die "cannot secure the staging directory: $stage_dir"
}

stage_new_install() {
  staged_binary=$stage_dir/$BINARY_NAME
  mv "$extracted_binary" "$staged_binary" \
    || die "cannot stage the verified binary beside the destination: $destination"
  chmod "$INSTALL_BINARY_MODE" "$staged_binary" \
    || die "cannot set the executable mode on the staged binary"
  is_single_link_regular_file "$staged_binary" \
    || die "staged binary is not a regular single-link file"
  staged_digest=$(sha256_file "$staged_binary") || exit 1
  [ "$staged_digest" = "$new_binary_digest" ] \
    || die "staged binary digest does not match the verified archive binary"

  staged_receipt=$stage_dir/$RECEIPT_FILE_NAME
  printf 'format=%s\nversion=%s\nsha256=%s\n' \
    "$RECEIPT_FORMAT" "$version" "$staged_digest" >"$staged_receipt" \
    || die "cannot write the staged receipt"
  chmod "$RECEIPT_MODE" "$staged_receipt" || die "cannot secure the staged receipt"
  parse_receipt_file "$staged_receipt" || die "staged receipt failed validation"
  [ "$receipt_version" = "$version" ] && [ "$receipt_sha" = "$staged_digest" ] \
    || die "staged receipt content does not match the selected identity"
}

backup_current_install() {
  backup_binary=$stage_dir/$PREVIOUS_BINARY_NAME
  backup_receipt=$stage_dir/$PREVIOUS_RECEIPT_NAME
  cp "$destination" "$backup_binary" \
    || die "cannot copy the current binary for retention; destination unchanged: $destination"
  cp "$receipt_path" "$backup_receipt" \
    || die "cannot copy the current receipt for retention; destination unchanged: $receipt_path"
  chmod "$INSTALL_BINARY_MODE" "$backup_binary" \
    || die "cannot set the retained binary mode; destination unchanged: $destination"
  is_single_link_regular_file "$backup_binary" \
    || die "retained binary copy is not a regular single-link file; destination unchanged"
  is_single_link_regular_file "$backup_receipt" \
    || die "retained receipt copy is not a regular single-link file; destination unchanged"
  backup_binary_digest=$(sha256_file "$backup_binary") || exit 1
  [ "$backup_binary_digest" = "$current_binary_digest" ] \
    || die "retained binary copy digest does not match the current binary; destination unchanged"
  backup_receipt_digest=$(sha256_file "$backup_receipt") || exit 1
  current_receipt_file_digest=$(sha256_file "$receipt_path") || exit 1
  [ "$backup_receipt_digest" = "$current_receipt_file_digest" ] \
    || die "retained receipt copy does not match the current receipt; destination unchanged"

  mutation_started=1
  mv -f "$backup_binary" "$previous_path" \
    || die "cannot move the retained binary into owned state; destination unchanged: $previous_path"
  previous_committed=1
  mv -f "$backup_receipt" "$previous_receipt_path" \
    || die "cannot move the retained receipt into owned state; destination unchanged: $previous_receipt_path"
  previous_receipt_committed=1
}

commit_binary() {
  mutation_started=1
  mv -f "$staged_binary" "$destination" || die "cannot commit the new binary at $destination"
  binary_committed=1
}

commit_receipt() {
  mutation_started=1
  mv -f "$staged_receipt" "$receipt_path" || die "cannot commit the installer receipt at $receipt_path"
  receipt_committed=1
}

print_integrity_notice() {
  if [ "$strict_signature" -eq 1 ]; then
    printf 'SHA-256 checksum and detached OpenPGP signature verified against the pinned key in this script.\n'
  else
    printf 'SHA-256 checksum verified, but checksums alone do not authenticate the publisher.\n'
  fi
}

print_path_hint() {
  case ":${PATH:-}:" in
    *":$bin_dir:"*) ;;
    *) printf 'Add %s to PATH to run %s.\n' "$bin_dir" "$BINARY_NAME" ;;
  esac
}

# ---------------------------------------------------------------------------
# Uninstall
# ---------------------------------------------------------------------------

collect_uninstall_state() {
  owned_previous=0
  unknown_state=0
  if [ -e "$previous_path" ] || [ -L "$previous_path" ] \
    || [ -e "$previous_receipt_path" ] || [ -L "$previous_receipt_path" ]; then
    if [ -e "$previous_path" ] && [ ! -L "$previous_path" ] \
      && [ -e "$previous_receipt_path" ] && [ ! -L "$previous_receipt_path" ] \
      && is_single_link_regular_file "$previous_path" \
      && is_single_link_regular_file "$previous_receipt_path" \
      && parse_receipt_file "$previous_receipt_path"; then
      retained_receipt_sha=$receipt_sha
      retained_binary_digest=$(sha256_file "$previous_path") || exit 1
      if [ "$retained_receipt_sha" = "$retained_binary_digest" ]; then
        owned_previous=1
      else
        unknown_state=1
      fi
    else
      unknown_state=1
    fi
  fi
  for state_entry in "$state_dir"/* "$state_dir"/.[!.]* "$state_dir"/..?*; do
    [ -e "$state_entry" ] || [ -L "$state_entry" ] || continue
    state_entry_name=${state_entry##*/}
    case $state_entry_name in
      "$RECEIPT_FILE_NAME" | "$PREVIOUS_BINARY_NAME" | "$PREVIOUS_RECEIPT_NAME") ;;
      *) unknown_state=1 ;;
    esac
  done
}

run_uninstall() {
  if [ ! -e "$bin_dir" ] && [ ! -L "$bin_dir" ]; then
    printf 'Nothing to uninstall at %s.\n' "$bin_dir"
    exit 0
  fi
  [ -d "$bin_dir" ] && [ ! -L "$bin_dir" ] \
    || die "bin directory is not a real directory: $bin_dir"
  [ -w "$bin_dir" ] && [ -x "$bin_dir" ] \
    || die "bin directory is not writable by this user: $bin_dir"
  require_common_tools

  if [ ! -e "$destination" ] && [ ! -L "$destination" ] \
    && [ ! -e "$state_dir" ] && [ ! -L "$state_dir" ]; then
    printf 'Nothing to uninstall at %s.\n' "$bin_dir"
    exit 0
  fi

  acquire_lock
  validate_owned_install
  collect_uninstall_state

  if [ "$owned_previous" -eq 1 ]; then
    mutation_started=1
    rm -f "$previous_path" || die "cannot remove retained previous binary: $previous_path"
    removed_previous=1
    rm -f "$previous_receipt_path" || die "cannot remove retained previous receipt: $previous_receipt_path"
    removed_previous_receipt=1
  fi
  mutation_started=1
  rm -f "$destination" || die "cannot remove owned binary: $destination"
  removed_destination=1
  rm -f "$receipt_path" || die "cannot remove owned receipt: $receipt_path"
  removed_receipt=1

  if [ "$unknown_state" -eq 1 ]; then
    printf 'install.sh: removed owned files; preserved unknown installer state entries in %s; incomplete cleanup\n' \
      "$state_dir" >&2
    exit 1
  fi
  if ! rmdir "$state_dir" 2>/dev/null; then
    printf 'install.sh: removed owned files; preserved remaining state in %s; incomplete cleanup\n' \
      "$state_dir" >&2
    exit 1
  fi
  printf 'Uninstalled %s from %s.\n' "$BINARY_NAME" "$destination"
}

# ---------------------------------------------------------------------------
# Installer run
# ---------------------------------------------------------------------------

perform_install() {
  work_dir=$(mktemp -d "${TMPDIR:-/tmp}/$WORK_PREFIX") \
    || die "cannot create a temporary directory"

  manifest_path=$work_dir/$MANIFEST_NAME
  fetch "$REPOSITORY_URL/releases/download/$version/$MANIFEST_NAME" "$manifest_path"

  if [ "$strict_signature" -eq 1 ]; then
    verify_signature "$manifest_path" "$SIGNATURE_NAME"
  fi

  selected_digest=$(validate_manifest "$manifest_path" "$expected_names" "$archive_name") || exit 1

  archive_path=$work_dir/$archive_name
  fetch "$REPOSITORY_URL/releases/download/$version/$archive_name" "$archive_path"
  actual_digest=$(sha256_file "$archive_path") || exit 1
  [ "$actual_digest" = "$selected_digest" ] \
    || die "SHA-256 checksum mismatch for $archive_name"

  extract_binary "$archive_path"
  new_binary_digest=$(sha256_file "$extracted_binary") || exit 1

  ensure_bin_dir
  acquire_lock
  determine_install_action

  if [ "$no_op" -eq 1 ]; then
    printf 'Chameleon %s is already installed with identical verified bytes at %s; no changes made.\n' \
      "$version" "$destination"
    print_integrity_notice
    exit 0
  fi

  if [ "$upgrade" -eq 1 ]; then
    validate_retained_pair_for_upgrade
  else
    create_state_dir
  fi

  create_stage_dir
  stage_new_install
  if [ "$upgrade" -eq 1 ]; then
    backup_current_install
  fi
  commit_binary
  commit_receipt

  printf 'Installed %s %s at %s\n' "$PROJECT_NAME" "$version" "$destination"
  if [ "$upgrade" -eq 1 ]; then
    printf 'Retained previous binary and receipt at %s and %s\n' \
      "$previous_path" "$previous_receipt_path"
  fi
  print_integrity_notice
  print_path_hint
}

# ---------------------------------------------------------------------------
# Execution
# ---------------------------------------------------------------------------

parse_options "$@"
validate_mode

if [ "$mode" = uninstall ]; then
  resolve_bin_dir
  set_install_paths
  initialize_runtime
  run_uninstall
else
  validate_version
  resolve_bin_dir
  set_install_paths
  select_platform
  set_archive_names
  initialize_runtime
  require_install_tools
  check_bin_dir_access
  perform_install
fi
