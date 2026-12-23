"""GitHub pull_request event payload mapping to typed policy context."""

from __future__ import annotations

from release_policy_json import (
    decode_json,
    expect_int,
    expect_object,
    expect_string,
)
from release_policy_records import (
    parse_bot_identity,
    parse_pull_endpoint,
    parse_repository,
)
from release_policy_types import EventState, fail


def parse_event(data: bytes) -> EventState:
    root = expect_object(decode_json(data, "GitHub event"), "GitHub event")
    repository = parse_repository(root.get("repository"), "event.repository")
    number = expect_int(root, "number", "event")
    sender = parse_bot_identity(root.get("sender"), "event.sender")
    pull = expect_object(root.get("pull_request"), "event.pull_request")
    if expect_int(pull, "number", "event.pull_request") != number:
        fail("event.pull_request.number does not match event.number")
    changed_files = expect_int(pull, "changed_files", "event.pull_request")
    if changed_files < 0:
        fail("event.pull_request.changed_files must be non-negative")
    return EventState(
        repository=repository,
        number=number,
        state=expect_string(pull, "state", "event.pull_request"),
        sender=sender,
        author=parse_bot_identity(pull.get("user"), "event.pull_request.user"),
        base=parse_pull_endpoint(pull.get("base"), "event.pull_request.base"),
        head=parse_pull_endpoint(pull.get("head"), "event.pull_request.head"),
        changed_files=changed_files,
    )
