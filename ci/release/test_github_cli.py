"""Public NativeGhTransport environment, response, and binary boundary tests."""

from __future__ import annotations

import io
import subprocess
import tempfile
import unittest
from functools import partial
from pathlib import Path
from typing import BinaryIO, cast
from unittest import mock

import github_cli
from github_cli import NativeGhTransport
from release_lane_records import ReleaseLaneError

SOURCE_VALUE = "synthetic-source-token"
TAP_VALUE = "synthetic-tap-token"
UNRELATED_VALUE = "synthetic-unrelated-secret"
RESPONSE_BOUND = 4 * 1024 * 1024


def _source_env() -> dict[str, str]:
    return {
        "PATH": "/owned/bin",
        "HOME": "/owned/home",
        "TMPDIR": "/owned/tmp",
        "GH_CONFIG_DIR": "/owned/config",
        "GITHUB_TOKEN": SOURCE_VALUE,
        "GH_TOKEN": TAP_VALUE,
        "GH_HOST": "untrusted.example",
        "AWS_SECRET_ACCESS_KEY": UNRELATED_VALUE,
        "SSH_AUTH_SOCK": "/owned/agent.sock",
        "GITHUB_TOKEN_EXTRA": "synthetic-extra",
    }


def _expected_child_env(token: str) -> dict[str, str]:
    return {
        "PATH": "/owned/bin",
        "HOME": "/owned/home",
        "TMPDIR": "/owned/tmp",
        "LC_ALL": "C",
        "LANG": "C",
        "GH_TOKEN": token,
        "GH_CONFIG_DIR": "/owned/config",
        "GH_HOST": "github.com",
        "GH_PROMPT_DISABLED": "1",
    }


def _transport(auth_variable: str = "GITHUB_TOKEN") -> NativeGhTransport:
    with mock.patch.object(github_cli.shutil, "which", return_value="/owned/bin/gh"):
        return NativeGhTransport.from_environment(_source_env(), auth_variable=auth_variable)


def _write_response(
    response: bytes, command: list[str], **kwargs: object
) -> subprocess.CompletedProcess[bytes]:
    cast("BinaryIO", kwargs["stdout"]).write(response)
    return subprocess.CompletedProcess(command, 0)


def _gh_command(method: str, accept: str, *tail: str) -> list[str]:
    return [
        "/owned/bin/gh",
        "api",
        "--hostname",
        "github.com",
        "--method",
        method,
        "--header",
        "X-GitHub-Api-Version: 2026-03-10",
        "--header",
        f"Accept: {accept}",
        *tail,
    ]


class BinaryProcess:
    def __init__(self, data: bytes, returncode: int) -> None:
        self.stdout = io.BytesIO(data)
        self.returncode = returncode
        self.killed = False

    def __enter__(self) -> BinaryProcess:
        return self

    def __exit__(self, *exc: object) -> None:
        return None

    def kill(self) -> None:
        self.killed = True

    def wait(self) -> int:
        return self.returncode


class NativeGhTransportTests(unittest.TestCase):
    def test_environment_token_selection_is_scrubbed_into_child(self) -> None:
        for auth_variable, expected in (
            ("GITHUB_TOKEN", SOURCE_VALUE),
            ("GH_TOKEN", TAP_VALUE),
        ):
            with self.subTest(auth_variable=auth_variable):
                transport = _transport(auth_variable)
                captures: list[tuple[list[str], dict[str, str]]] = []

                def run_stub(
                    command: list[str],
                    *,
                    captured: list[tuple[list[str], dict[str, str]]] = captures,
                    **kwargs: object,
                ) -> subprocess.CompletedProcess[bytes]:
                    captured.append((command, cast("dict[str, str]", kwargs["env"])))
                    cast("BinaryIO", kwargs["stdout"]).write(b'{"ok":true}')
                    return subprocess.CompletedProcess(command, 0)

                with mock.patch.object(github_cli.subprocess, "run", side_effect=run_stub):
                    response = transport.read_json("GET", "repos/soulcodex/chameleon")
                self.assertEqual(response, b'{"ok":true}')
                command, child_env = captures[0]
                self.assertEqual(child_env, _expected_child_env(expected))
                self.assertNotIn(UNRELATED_VALUE, child_env.values())
                self.assertEqual(
                    command,
                    _gh_command("GET", "application/vnd.github+json", "repos/soulcodex/chameleon"),
                )

    def test_read_json_delivers_bytes_and_enforces_response_bound(self) -> None:
        transport = _transport()
        for response in (b"", b'{"sha":"value"}', b"z" * RESPONSE_BOUND):
            with self.subTest(size=len(response)):
                with mock.patch.object(
                    github_cli.subprocess, "run", side_effect=partial(_write_response, response)
                ):
                    self.assertEqual(
                        transport.read_json("GET", "repos/soulcodex/chameleon"), response
                    )
        oversized = b"x" * (RESPONSE_BOUND + 1)
        with mock.patch.object(
            github_cli.subprocess, "run", side_effect=partial(_write_response, oversized)
        ):
            with self.assertRaises(ReleaseLaneError) as caught:
                transport.read_json("GET", "repos/soulcodex/chameleon")
        self.assertIn("GitHub API response exceeds the bounded readback", str(caught.exception))

    def test_read_json_reports_diagnostics_and_spawn_errors(self) -> None:
        transport = _transport()

        def run_failure(command: list[str], **kwargs: object) -> subprocess.CompletedProcess[bytes]:
            del kwargs
            return subprocess.CompletedProcess(command, 1, None, b"provider rejected request\n")

        with mock.patch.object(github_cli.subprocess, "run", side_effect=run_failure):
            with self.assertRaises(ReleaseLaneError) as caught:
                transport.read_json("GET", "repos/soulcodex/chameleon")
        self.assertIn("gh api failed: provider rejected request", str(caught.exception))
        with mock.patch.object(github_cli.subprocess, "run", side_effect=OSError("denied")):
            with self.assertRaises(ReleaseLaneError) as caught:
                transport.read_json("GET", "repos/soulcodex/chameleon")
        self.assertIn("cannot run gh: denied", str(caught.exception))

    def test_run_silent_requests_fixed_command_and_reports_failure(self) -> None:
        transport = _transport("GH_TOKEN")
        calls: list[tuple[list[str], dict[str, object]]] = []

        def run_stub(command: list[str], **kwargs: object) -> subprocess.CompletedProcess[bytes]:
            calls.append((command, kwargs))
            return subprocess.CompletedProcess(command, 0)

        with mock.patch.object(github_cli.subprocess, "run", side_effect=run_stub):
            transport.run_silent(
                "PATCH",
                "repos/soulcodex/chameleon/releases/77",
                ("--field", "draft=false"),
            )
        command, kwargs = calls[0]
        self.assertEqual(
            command,
            _gh_command(
                "PATCH",
                "application/vnd.github+json",
                "--field",
                "draft=false",
                "--silent",
                "repos/soulcodex/chameleon/releases/77",
            ),
        )
        self.assertEqual(kwargs["stdout"], subprocess.DEVNULL)
        self.assertEqual(kwargs["stderr"], subprocess.PIPE)
        self.assertEqual(cast("dict[str, str]", kwargs["env"]), _expected_child_env(TAP_VALUE))

        def run_failure(command: list[str], **kwargs: object) -> subprocess.CompletedProcess[bytes]:
            del kwargs
            return subprocess.CompletedProcess(command, 1, None, b"silent failure\n")

        with mock.patch.object(github_cli.subprocess, "run", side_effect=run_failure):
            with self.assertRaises(ReleaseLaneError) as caught:
                transport.run_silent("PATCH", "repos/soulcodex/chameleon/releases/77")
        self.assertIn("gh api failed: silent failure", str(caught.exception))

    def test_download_binary_delivers_bytes_to_new_destination(self) -> None:
        transport = _transport()
        data = b"\x00binary release asset\xff" * 3
        process = BinaryProcess(data, 0)
        calls: list[tuple[list[str], dict[str, object]]] = []

        def popen_stub(command: list[str], **kwargs: object) -> BinaryProcess:
            calls.append((command, kwargs))
            return process

        with tempfile.TemporaryDirectory() as raw:
            destination = Path(raw) / "asset.bin"
            with mock.patch.object(github_cli.subprocess, "Popen", side_effect=popen_stub):
                size = transport.download_binary(
                    "repos/soulcodex/chameleon/releases/assets/9",
                    destination,
                    max_bytes=len(data),
                )
            self.assertEqual(size, len(data))
            self.assertEqual(destination.read_bytes(), data)
            self.assertFalse(process.killed)
        command, kwargs = calls[0]
        self.assertEqual(
            command,
            _gh_command(
                "GET",
                "application/octet-stream",
                "repos/soulcodex/chameleon/releases/assets/9",
            ),
        )
        self.assertEqual(kwargs["stdout"], subprocess.PIPE)
        self.assertEqual(cast("dict[str, str]", kwargs["env"]), _expected_child_env(SOURCE_VALUE))

    def test_download_binary_refuses_over_bound_and_cleans_partial_output(self) -> None:
        transport = _transport()
        process = BinaryProcess(b"0123456789", 0)
        with tempfile.TemporaryDirectory() as raw:
            destination = Path(raw) / "bounded.bin"
            with mock.patch.object(github_cli.subprocess, "Popen", return_value=process):
                with self.assertRaises(ReleaseLaneError) as caught:
                    transport.download_binary(
                        "repos/soulcodex/chameleon/releases/assets/9",
                        destination,
                        max_bytes=9,
                    )
            self.assertIn("exceeds the expected byte bound", str(caught.exception))
            self.assertTrue(process.killed)
            self.assertFalse(destination.exists())
            self.assertEqual(list(Path(raw).iterdir()), [])

    def test_download_binary_reports_failed_producer_and_cleans_partial_output(self) -> None:
        transport = _transport()
        process = BinaryProcess(b"partial", 1)

        def popen_stub(command: list[str], **kwargs: object) -> BinaryProcess:
            del command
            cast("BinaryIO", kwargs["stderr"]).write(b"provider stream failure\n")
            return process

        with tempfile.TemporaryDirectory() as raw:
            destination = Path(raw) / "failed.bin"
            with mock.patch.object(github_cli.subprocess, "Popen", side_effect=popen_stub):
                with self.assertRaises(ReleaseLaneError) as caught:
                    transport.download_binary(
                        "repos/soulcodex/chameleon/releases/assets/9",
                        destination,
                        max_bytes=100,
                    )
            self.assertIn("gh api failed: provider stream failure", str(caught.exception))
            self.assertFalse(process.killed)
            self.assertFalse(destination.exists())
            self.assertEqual(list(Path(raw).iterdir()), [])

    def test_download_binary_does_not_clobber_existing_destination(self) -> None:
        transport = _transport()
        with tempfile.TemporaryDirectory() as raw:
            destination = Path(raw) / "existing.bin"
            destination.write_bytes(b"keep-existing")
            with mock.patch.object(github_cli.subprocess, "Popen") as popen:
                with self.assertRaises(ReleaseLaneError) as caught:
                    transport.download_binary(
                        "repos/soulcodex/chameleon/releases/assets/9",
                        destination,
                        max_bytes=100,
                    )
            self.assertIn("cannot write binary download destination", str(caught.exception))
            self.assertEqual(destination.read_bytes(), b"keep-existing")
            popen.assert_not_called()


if __name__ == "__main__":
    unittest.main()
