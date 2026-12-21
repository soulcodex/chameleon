"""Typed release-policy data and pinned public metadata identity."""

from __future__ import annotations

import re
from dataclasses import dataclass
from typing import NoReturn

EXPECTED_REPOSITORY = "soulcodex/chameleon"
EXPECTED_BASE_REF = "main"
METADATA_HEAD_REF = "release-please--branches--main"
EXPECTED_BOT_ID = 369084751
EXPECTED_BOT_LOGIN = "chameleon-s-automation[bot]"
EXPECTED_BOT_TYPE = "Bot"
MANIFEST_PATH = ".release-please-manifest.json"
CHANGELOG_PATH = "CHANGELOG.md"
INSTALLER_PATH = "install.sh"
DATA_MODE = "100644"
REGULAR_MODES = frozenset({"100644", "100755"})
API_BASE_URL = "https://api.github.com"
API_VERSION = "2022-11-28"
HTTP_STATUS_OK = 200
PER_PAGE = 100
MAX_PULL_FILES = 3000
MAX_PAGES = 30
MAX_TREE_ENTRIES = 100_000
MAX_BLOB_BYTES = 4 * 1024 * 1024
MAX_API_RESPONSE_BYTES = 16 * 1024 * 1024
REQUEST_TIMEOUT_SECONDS = 30
COMMIT_SHA_PATTERN = re.compile(r"^(?:[0-9a-f]{40}|[0-9a-f]{64})$")
VERSION_PATTERN = re.compile(r"^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$")


class ReleasePolicyError(ValueError):
    """Raised when trusted policy cannot verify safe classification data."""


def fail(message: str) -> NoReturn:
    raise ReleasePolicyError(message)


def validate_commit_sha(value: str, label: str) -> str:
    if not COMMIT_SHA_PATTERN.fullmatch(value):
        fail(f"{label} must be a full lowercase commit ID")
    return value


def canonical_version(value: str) -> tuple[int, int, int] | None:
    match = VERSION_PATTERN.fullmatch(value)
    if match is None:
        return None
    return int(match.group(1)), int(match.group(2)), int(match.group(3))


@dataclass(frozen=True)
class BotIdentity:
    user_id: int
    login: str
    account_type: str

    def is_pinned(self) -> bool:
        return (
            self.user_id == EXPECTED_BOT_ID
            and self.login == EXPECTED_BOT_LOGIN
            and self.account_type == EXPECTED_BOT_TYPE
        )


@dataclass(frozen=True)
class RepositoryIdentity:
    numeric_id: int
    full_name: str


@dataclass(frozen=True)
class PullEndpoint:
    ref: str
    sha: str
    repository: RepositoryIdentity


@dataclass(frozen=True)
class PullState:
    number: int
    state: str
    author: BotIdentity
    base: PullEndpoint
    head: PullEndpoint
    changed_files: int


@dataclass(frozen=True)
class EventState:
    repository: RepositoryIdentity
    number: int
    state: str
    sender: BotIdentity
    author: BotIdentity
    base: PullEndpoint
    head: PullEndpoint
    changed_files: int


@dataclass(frozen=True)
class PullFile:
    filename: str
    status: str
    sha: str
    previous_filename: str | None


@dataclass(frozen=True)
class TreeEntry:
    path: str
    mode: str
    kind: str
    sha: str
    size: int | None


@dataclass(frozen=True)
class TreeSnapshot:
    sha: str
    entries: tuple[TreeEntry, ...]


@dataclass(frozen=True)
class PolicyDecision:
    metadata_only: bool
    head_sha: str
