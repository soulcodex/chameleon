"""Pure Homebrew formula rendering and managed-formula version policy."""

from __future__ import annotations

import re
from collections.abc import Mapping

from release_manifest import (
    PROJECT_NAME,
    TARGETS,
    expected_archives,
    fail,
    resolve_release_version,
)

RELEASE_REPOSITORY = "soulcodex/chameleon"
RELEASE_BASE_URL = f"https://github.com/{RELEASE_REPOSITORY}/releases/download"
VERSION_TEXT = r"(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)"
VERSION_PATTERN = re.compile(rf"^{VERSION_TEXT}$")
SHA256_PATTERN = re.compile(r"^[0-9a-f]{64}$")
PLACEHOLDER_PATTERN = re.compile(r"\{\{([^{}]+)\}\}")
TARGET_SLUGS = tuple(f"{target.os_name}_{target.arch}".upper() for target in TARGETS)
URL_PATTERN = re.compile(
    rf"^{re.escape(RELEASE_BASE_URL)}/v(?P<tag>{VERSION_TEXT})/"
    rf"{re.escape(PROJECT_NAME)}_(?P<version>{VERSION_TEXT})_(?P<os>darwin|linux)_"
    r"(?P<arch>amd64|arm64)\.tar\.gz$"
)


def _expected_tokens() -> set[str]:
    return {f"{kind}_{slug}" for slug in TARGET_SLUGS for kind in ("URL", "SHA256")}


def _validate_template_tokens(template: str) -> list[str]:
    tokens = PLACEHOLDER_PATTERN.findall(template)
    expected = _expected_tokens()
    if len(tokens) != len(expected) or set(tokens) != expected:
        fail("formula template placeholders do not match the canonical release fields")
    return tokens


def _render_values(tag: str, digests: Mapping[str, str]) -> dict[str, str]:
    version = resolve_release_version(tag)
    archives = expected_archives(version)
    if set(digests) != set(archives):
        fail("verified manifest does not match the expected release archive set")
    values: dict[str, str] = {}
    for name, target in archives.items():
        digest = digests[name]
        if SHA256_PATTERN.fullmatch(digest) is None:
            fail(f"release manifest digest is not canonical SHA256: {name}")
        slug = f"{target.os_name}_{target.arch}".upper()
        values[f"URL_{slug}"] = f"{RELEASE_BASE_URL}/{tag}/{name}"
        values[f"SHA256_{slug}"] = digest
    return values


def render_formula(template: str, tag: str, digests: Mapping[str, str]) -> str:
    """Render the canonical single-formula Homebrew DSL from verified digests."""
    _validate_template_tokens(template)
    values = _render_values(tag, digests)
    rendered = template
    for name in sorted(values):
        rendered = rendered.replace("{{" + name + "}}", values[name])
    if PLACEHOLDER_PATTERN.search(rendered) is not None:
        fail("rendered formula still contains unresolved template placeholders")
    return rendered


def _layout_pattern(template: str) -> tuple[re.Pattern[str], list[str]]:
    tokens = _validate_template_tokens(template)
    parts: list[str] = []
    cursor = 0
    for match in PLACEHOLDER_PATTERN.finditer(template):
        parts.append(re.escape(template[cursor : match.start()]))
        parts.append(r'([^"\r\n]+)')
        cursor = match.end()
    parts.append(re.escape(template[cursor:]))
    return re.compile("".join(parts)), tokens


def _managed_url_version(value: str, slug: str) -> str:
    match = URL_PATTERN.fullmatch(value)
    if match is None:
        fail("existing managed formula contains a non-canonical release URL")
    if match.group("tag") != match.group("version"):
        fail("existing managed formula URL tag and filename version differ")
    if f"{match.group('os')}_{match.group('arch')}".upper() != slug:
        fail("existing managed formula URL targets a different platform")
    return match.group("version")


def managed_formula_version(template: str, data: bytes) -> str:
    """Return the version of a canonical managed formula, rejecting all other layouts."""
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        fail("existing formula is not valid UTF-8")
    pattern, tokens = _layout_pattern(template)
    match = pattern.fullmatch(text)
    if match is None:
        fail("existing formula layout is not a canonical managed formula")
    captured = dict(zip(tokens, match.groups(), strict=True))
    versions: set[str] = set()
    for slug in TARGET_SLUGS:
        digest = captured[f"SHA256_{slug}"]
        if SHA256_PATTERN.fullmatch(digest) is None:
            fail("existing managed formula contains a non-canonical SHA256 digest")
        versions.add(_managed_url_version(captured[f"URL_{slug}"], slug))
    if len(versions) != 1:
        fail("existing managed formula mixes release versions")
    return versions.pop()


def _version_key(version: str) -> tuple[int, int, int]:
    if VERSION_PATTERN.fullmatch(version) is None:
        fail("formula version is not canonical MAJOR.MINOR.PATCH")
    major, minor, patch = version.split(".")
    return int(major), int(minor), int(patch)


def decide_formula_action(
    template: str,
    existing: bytes | None,
    tag: str,
    digests: Mapping[str, str],
) -> tuple[str, bytes]:
    """Select create/update/no-op or refuse conflict, newer, and unknown layouts."""
    version = resolve_release_version(tag)
    content = render_formula(template, tag, digests).encode("utf-8")
    if existing is None:
        return "created", content
    existing_version = managed_formula_version(template, existing)
    candidate_key = _version_key(version)
    existing_key = _version_key(existing_version)
    if candidate_key < existing_key:
        fail(f"existing tap formula version {existing_version} is newer than release {version}")
    if candidate_key == existing_key:
        if existing != content:
            fail(f"existing tap formula version {version} has different content")
        return "unchanged", content
    return "updated", content
