"""GitHub HTTP transport and strict pagination link validation."""

from __future__ import annotations

import re
import urllib.error
import urllib.parse
import urllib.request
from collections.abc import Mapping
from dataclasses import dataclass
from typing import Protocol

from release_policy_types import (
    EXPECTED_REPOSITORY,
    MAX_API_RESPONSE_BYTES,
    MAX_PAGES,
    PER_PAGE,
    REQUEST_TIMEOUT_SECONDS,
    ReleasePolicyError,
    fail,
)

LINK_PART_PATTERN = re.compile(r'^\s*<([^<>]+)>\s*;\s*rel="([a-z]+)"\s*$')
PAGE_PATTERN = re.compile(r"^[1-9][0-9]*$")
ALLOWED_LINK_RELS = frozenset({"first", "last", "next", "prev"})
PAGE_QUERY_PARAM_COUNT = 2


@dataclass(frozen=True)
class HttpRequest:
    url: str
    headers: Mapping[str, str]


@dataclass(frozen=True)
class HttpResponse:
    status: int
    headers: Mapping[str, str]
    body: bytes


class HttpTransport(Protocol):
    def request(self, request: HttpRequest) -> HttpResponse:
        """Execute one read-only GitHub API request."""


class UrllibTransport:
    def request(self, request: HttpRequest) -> HttpResponse:
        api_request = urllib.request.Request(  # noqa: S310
            request.url, headers=dict(request.headers), method="GET"
        )
        try:
            with urllib.request.urlopen(  # noqa: S310
                api_request, timeout=REQUEST_TIMEOUT_SECONDS
            ) as response:
                body = response.read(MAX_API_RESPONSE_BYTES + 1)
                if len(body) > MAX_API_RESPONSE_BYTES:
                    fail("GitHub API response exceeds bound")
                headers = {str(key): str(value) for key, value in response.headers.items()}
                return HttpResponse(int(response.status), headers, body)
        except urllib.error.HTTPError as error:
            raise ReleasePolicyError(f"GitHub API returned HTTP {error.code}") from None
        except (urllib.error.URLError, TimeoutError, OSError):
            raise ReleasePolicyError("GitHub API read failed") from None


def _parse_link_parts(header: str) -> dict[str, str]:
    links: dict[str, str] = {}
    for raw_part in header.split(","):
        match = LINK_PART_PATTERN.fullmatch(raw_part)
        if match is None:
            fail("GitHub pagination link header is malformed")
        url, relation = match.groups()
        if relation not in ALLOWED_LINK_RELS or relation in links:
            fail("GitHub pagination link relations are invalid")
        links[relation] = url
    return links


def _validate_page_url(url: str, number: int, repository_id: int) -> int:
    parts = urllib.parse.urlsplit(url)
    if parts.scheme != "https" or parts.netloc != "api.github.com" or parts.fragment:
        fail("GitHub pagination link origin is invalid")
    allowed_paths = {
        f"/repos/{EXPECTED_REPOSITORY}/pulls/{number}/files",
        f"/repositories/{repository_id}/pulls/{number}/files",
    }
    if parts.path not in allowed_paths:
        fail("GitHub pagination link path is invalid")
    pairs = urllib.parse.parse_qsl(parts.query, keep_blank_values=True)
    keys = [key for key, _ in pairs]
    if len(pairs) != PAGE_QUERY_PARAM_COUNT or set(keys) != {"per_page", "page"}:
        fail("GitHub pagination link query is invalid")
    values = dict(pairs)
    if values["per_page"] != str(PER_PAGE) or not PAGE_PATTERN.fullmatch(values["page"]):
        fail("GitHub pagination page query is invalid")
    page = int(values["page"])
    if page < 1 or page > MAX_PAGES:
        fail("GitHub pagination page is outside bounds")
    return page


def validate_link_header(
    header: str, current_page: int, number: int, repository_id: int
) -> str | None:
    if not header.strip():
        return None
    links = _parse_link_parts(header)
    pages: dict[str, int] = {}
    for relation, url in links.items():
        pages[relation] = _validate_page_url(url, number, repository_id)
    if "next" in pages and pages["next"] != current_page + 1:
        fail("GitHub pagination next page does not advance by one")
    if "prev" in pages and pages["prev"] != current_page - 1:
        fail("GitHub pagination prev page does not precede by one")
    if "first" in pages and pages["first"] != 1:
        fail("GitHub pagination first page is invalid")
    if "last" in pages and pages["last"] < current_page:
        fail("GitHub pagination last page is invalid")
    return links.get("next")
