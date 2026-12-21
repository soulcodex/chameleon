"""Typed mapping for consumed GitHub REST pull request records."""

from __future__ import annotations

from release_policy_json import (
    expect_int,
    expect_object,
    expect_string,
    optional_string,
)
from release_policy_types import (
    BotIdentity,
    PullEndpoint,
    PullFile,
    PullState,
    RepositoryIdentity,
    fail,
    validate_commit_sha,
)


def parse_bot_identity(value: object, label: str) -> BotIdentity:
    obj = expect_object(value, label)
    return BotIdentity(
        user_id=expect_int(obj, "id", label),
        login=expect_string(obj, "login", label),
        account_type=expect_string(obj, "type", label),
    )


def parse_repository(value: object, label: str) -> RepositoryIdentity:
    obj = expect_object(value, label)
    return RepositoryIdentity(
        numeric_id=expect_int(obj, "id", label),
        full_name=expect_string(obj, "full_name", label),
    )


def parse_pull_endpoint(value: object, label: str) -> PullEndpoint:
    obj = expect_object(value, label)
    sha = validate_commit_sha(expect_string(obj, "sha", label), f"{label}.sha")
    return PullEndpoint(
        ref=expect_string(obj, "ref", label),
        sha=sha,
        repository=parse_repository(obj.get("repo"), f"{label}.repo"),
    )


def parse_pull_state(value: object, label: str) -> PullState:
    obj = expect_object(value, label)
    changed_files = expect_int(obj, "changed_files", label)
    if changed_files < 0:
        fail(f"{label}.changed_files must be non-negative")
    return PullState(
        number=expect_int(obj, "number", label),
        state=expect_string(obj, "state", label),
        author=parse_bot_identity(obj.get("user"), f"{label}.user"),
        base=parse_pull_endpoint(obj.get("base"), f"{label}.base"),
        head=parse_pull_endpoint(obj.get("head"), f"{label}.head"),
        changed_files=changed_files,
    )


def parse_pull_file(value: object, label: str) -> PullFile:
    obj = expect_object(value, label)
    filename = expect_string(obj, "filename", label)
    if not filename:
        fail(f"{label}.filename must not be empty")
    sha = validate_commit_sha(expect_string(obj, "sha", label), f"{label}.sha")
    return PullFile(
        filename=filename,
        status=expect_string(obj, "status", label),
        sha=sha,
        previous_filename=optional_string(obj, "previous_filename", label),
    )
