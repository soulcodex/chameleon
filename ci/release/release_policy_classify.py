"""Trusted release-metadata eligibility and fail-closed classification."""

from __future__ import annotations

from release_policy_content import evaluate_metadata_changes
from release_policy_github import GitHubAPI
from release_policy_types import (
    EXPECTED_BASE_REF,
    EXPECTED_REPOSITORY,
    MAX_PULL_FILES,
    METADATA_HEAD_REF,
    EventState,
    PolicyDecision,
    PullFile,
    PullState,
    fail,
)


def _full_decision(event: EventState) -> PolicyDecision:
    return PolicyDecision(metadata_only=False, head_sha=event.head.sha)


def _event_eligibility(
    event: EventState, event_name: str, repository: str
) -> PolicyDecision | None:
    if event_name != "pull_request" or repository != EXPECTED_REPOSITORY:
        return _full_decision(event)
    if (
        event.repository.full_name != repository
        or event.base.repository != event.repository
        or event.repository.full_name != EXPECTED_REPOSITORY
    ):
        fail("event repository identity does not match expected repository")
    if not event.sender.is_pinned() or not event.author.is_pinned():
        return _full_decision(event)
    if event.head.repository != event.repository:
        return _full_decision(event)
    if event.base.ref != EXPECTED_BASE_REF or event.head.ref != METADATA_HEAD_REF:
        return _full_decision(event)
    if event.state != "open":
        return _full_decision(event)
    if event.changed_files >= MAX_PULL_FILES:
        fail("pull request file count reaches API cap")
    return None


def _current_pull_matches(before: PullState, event: EventState) -> PolicyDecision | None:
    if before.number != event.number:
        fail("current pull request number does not match event")
    if before.base.repository != event.repository:
        fail("current pull request base repository does not match event")
    if before.head.repository != before.base.repository:
        fail("current pull request head repository drifted")
    if before.state != event.state:
        fail("current pull request state drifted")
    if before.author != event.author:
        fail("current pull request author drifted")
    if before.base.ref != event.base.ref or before.head.ref != event.head.ref:
        fail("current pull request branch drifted")
    if before.changed_files != event.changed_files:
        fail("current pull request changed_files does not match event")
    if before.changed_files >= MAX_PULL_FILES:
        fail("pull request file count reaches API cap")
    if before.base.sha != event.base.sha or before.head.sha != event.head.sha:
        return _full_decision(event)
    return None


def _validate_file_list(files: list[PullFile], expected_count: int) -> None:
    if len(files) != expected_count:
        fail("pull request files count does not match current pull request")
    seen: set[str] = set()
    for item in files:
        if item.filename in seen:
            fail("pull request file list contains duplicate path")
        seen.add(item.filename)


def classify_policy(
    event: EventState,
    event_name: str,
    repository: str,
    api: GitHubAPI,
) -> PolicyDecision:
    early = _event_eligibility(event, event_name, repository)
    if early is not None:
        return early
    before = api.get_pull(event.number)
    stale = _current_pull_matches(before, event)
    if stale is not None:
        return stale
    files = api.list_pull_files(event.number, before.base.repository.numeric_id)
    _validate_file_list(files, before.changed_files)
    metadata_only = evaluate_metadata_changes(api, before.base.sha, before.head.sha, files)
    after = api.get_pull(event.number)
    if after != before:
        fail("pull request state drifted during policy reads")
    return PolicyDecision(metadata_only=metadata_only, head_sha=event.head.sha)
