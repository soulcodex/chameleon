"""Shared bounded native gh API process transport with fixed host and API version."""

from __future__ import annotations

import os
import shutil
import subprocess
import tempfile
from collections.abc import Mapping
from pathlib import Path
from typing import BinaryIO

from release_lane_records import fail

API_VERSION = "2026-03-10"
GITHUB_HOST = "github.com"
JSON_ACCEPT = "application/vnd.github+json"
BINARY_ACCEPT = "application/octet-stream"
DIAGNOSTIC_LIMIT = 500
MAX_RESPONSE_BYTES = 4 * 1024 * 1024
BINARY_CHUNK_SIZE = 1024 * 1024
DEFAULT_PATH = "/usr/bin:/bin"


def _diagnostic(data: bytes) -> str:
    text = data.decode("utf-8", errors="replace").strip()
    if not text:
        return "no diagnostic output"
    return text[-DIAGNOSTIC_LIMIT:]


def _scrubbed_env(source: Mapping[str, str], token: str, config_dir: str) -> dict[str, str]:
    return {
        "PATH": source.get("PATH", DEFAULT_PATH),
        "HOME": source.get("HOME") or tempfile.gettempdir(),
        "TMPDIR": source.get("TMPDIR") or tempfile.gettempdir(),
        "LC_ALL": "C",
        "LANG": "C",
        "GH_TOKEN": token,
        "GH_CONFIG_DIR": config_dir,
        "GH_HOST": GITHUB_HOST,
        "GH_PROMPT_DISABLED": "1",
    }


class NativeGhTransport:
    """Fixed-host native gh transport with bounded JSON and binary output."""

    def __init__(self, binary: str, env: dict[str, str]) -> None:
        self._binary = binary
        self._env = env

    @classmethod
    def from_environment(
        cls,
        environ: Mapping[str, str] | None = None,
        *,
        auth_variable: str = "GITHUB_TOKEN",
    ) -> NativeGhTransport:
        source = os.environ if environ is None else environ
        binary = shutil.which("gh", path=source.get("PATH", DEFAULT_PATH))
        if binary is None:
            fail("gh is not available on PATH")
        token = source.get(auth_variable, "")
        if not token:
            fail(f"{auth_variable} is required")
        config_dir = source.get("GH_CONFIG_DIR", "")
        if not config_dir:
            fail("job-owned GH_CONFIG_DIR is required")
        return cls(binary, _scrubbed_env(source, token, config_dir))

    def _command(
        self,
        method: str,
        endpoint: str,
        extra: tuple[str, ...],
        *,
        accept: str,
        silent: bool,
    ) -> list[str]:
        command = [
            self._binary,
            "api",
            "--hostname",
            GITHUB_HOST,
            "--method",
            method,
            "--header",
            f"X-GitHub-Api-Version: {API_VERSION}",
            "--header",
            f"Accept: {accept}",
            *extra,
        ]
        if silent:
            command.append("--silent")
        command.append(endpoint)
        return command

    def read_json(self, method: str, endpoint: str, extra: tuple[str, ...] = ()) -> bytes:
        command = self._command(method, endpoint, extra, accept=JSON_ACCEPT, silent=False)
        with tempfile.TemporaryFile() as output:
            try:
                result = subprocess.run(  # noqa: S603
                    command,
                    stdout=output,
                    stderr=subprocess.PIPE,
                    env=self._env,
                    check=False,
                )
            except OSError as error:
                fail(f"cannot run gh: {error}")
            if result.returncode != 0:
                fail(f"gh api failed: {_diagnostic(result.stderr)}")
            output.seek(0, os.SEEK_END)
            if output.tell() > MAX_RESPONSE_BYTES:
                fail("GitHub API response exceeds the bounded readback")
            output.seek(0)
            return output.read()

    def run_silent(self, method: str, endpoint: str, extra: tuple[str, ...] = ()) -> None:
        command = self._command(method, endpoint, extra, accept=JSON_ACCEPT, silent=True)
        try:
            result = subprocess.run(  # noqa: S603
                command,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.PIPE,
                env=self._env,
                check=False,
            )
        except OSError as error:
            fail(f"cannot run gh: {error}")
        if result.returncode != 0:
            fail(f"gh api failed: {_diagnostic(result.stderr)}")

    def _stream_binary(self, command: list[str], writer: BinaryIO, max_bytes: int) -> int:
        with tempfile.TemporaryFile() as stderr_file:
            try:
                with subprocess.Popen(  # noqa: S603
                    command,
                    stdout=subprocess.PIPE,
                    stderr=stderr_file,
                    env=self._env,
                ) as process:
                    stdout = process.stdout
                    if stdout is None:
                        fail("gh binary output pipe is unavailable")
                    total = 0
                    for chunk in iter(lambda: stdout.read(BINARY_CHUNK_SIZE), b""):
                        total += len(chunk)
                        if total > max_bytes:
                            process.kill()
                            fail("GitHub API binary response exceeds the expected byte bound")
                        writer.write(chunk)
                    returncode = process.wait()
            except OSError as error:
                fail(f"cannot run gh: {error}")
            if returncode != 0:
                stderr_file.seek(0)
                fail(f"gh api failed: {_diagnostic(stderr_file.read())}")
            return total

    def download_binary(self, endpoint: str, destination: Path, *, max_bytes: int) -> int:
        if max_bytes < 0:
            fail("binary download byte bound must not be negative")
        command = self._command("GET", endpoint, (), accept=BINARY_ACCEPT, silent=False)
        opened = False
        completed = False
        try:
            with destination.open("xb") as writer:
                opened = True
                size = self._stream_binary(command, writer, max_bytes)
                completed = True
                return size
        except OSError as error:
            fail(f"cannot write binary download destination: {error}")
        finally:
            if opened and not completed:
                destination.unlink(missing_ok=True)
