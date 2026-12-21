"""Installer PATH fixtures for fake network, host, and failure injection."""

from __future__ import annotations

import shlex
from pathlib import Path

from test_process_fixtures import require_tool

PUBLIC_KEY_NAME = "public.asc"


def write_fake_curl(fake_bin: Path, fixture_dir: Path) -> None:
    script = fake_bin / "curl"
    fixture = shlex.quote(str(fixture_dir))
    contents = f"""#!/bin/sh
output=
url=
while [ "$#" -gt 0 ]; do
  case $1 in
    --output)
      shift
      output=$1
      ;;
    http://* | https://*)
      url=$1
      ;;
  esac
  shift
done
[ -n "$output" ] && [ -n "$url" ] || exit 2
case $url in
  "https://github.com/soulcodex/chameleon/releases/download/"*)
    name=${{url##*/}}
    source={fixture}/$name
    ;;
  "https://raw.githubusercontent.com/soulcodex/chameleon/"*"/release/public.asc")
    source={fixture}/{PUBLIC_KEY_NAME}
    ;;
  *)
    exit 22
    ;;
esac
[ -f "$source" ] || exit 22
cat "$source" >"$output"
"""
    script.write_text(contents, encoding="utf-8")
    script.chmod(0o755)


def write_fake_uname(fake_bin: Path, system_name: str, machine: str) -> None:
    script = fake_bin / "uname"
    contents = f"""#!/bin/sh
case ${{1:-}} in
  -s) printf '%s\\n' {shlex.quote(system_name)} ;;
  -m) printf '%s\\n' {shlex.quote(machine)} ;;
  *) exit 1 ;;
esac
"""
    script.write_text(contents, encoding="utf-8")
    script.chmod(0o755)


def write_failing_mv(fake_bin: Path, fail_target: str) -> None:
    script = fake_bin / "mv"
    real_mv = require_tool("mv")
    contents = f"""#!/bin/sh
last=
for argument in "$@"; do
  last=$argument
done
if [ "$last" = {shlex.quote(fail_target)} ]; then
  printf '%s\\n' 'simulated mv failure' >&2
  exit 1
fi
exec {shlex.quote(real_mv)} "$@"
"""
    script.write_text(contents, encoding="utf-8")
    script.chmod(0o755)


def write_failing_cp(fake_bin: Path, fail_basename: str) -> None:
    script = fake_bin / "cp"
    real_cp = require_tool("cp")
    contents = f"""#!/bin/sh
last=
for argument in "$@"; do
  last=$argument
done
name=${{last##*/}}
if [ "$name" = {shlex.quote(fail_basename)} ]; then
  printf '%s\\n' 'simulated cp failure' >&2
  exit 1
fi
exec {shlex.quote(real_cp)} "$@"
"""
    script.write_text(contents, encoding="utf-8")
    script.chmod(0o755)


def write_marker_tool(fake_bin: Path, tool_name: str, marker: Path) -> None:
    script = fake_bin / tool_name
    contents = f"""#!/bin/sh
printf '%s\\n' invoked > {shlex.quote(str(marker))}
exit 97
"""
    script.write_text(contents, encoding="utf-8")
    script.chmod(0o755)
