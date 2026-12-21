"""Strict JSON decoding and bounded typed field extraction for policy data."""

from __future__ import annotations

import json
from typing import cast

from release_policy_types import fail


class DuplicateJsonKeyError(ValueError):
    """Raised when a parsed JSON object repeats a key."""


def _unique_object(pairs: list[tuple[str, object]]) -> dict[str, object]:
    result: dict[str, object] = {}
    for key, value in pairs:
        if key in result:
            raise DuplicateJsonKeyError()
        result[key] = value
    return result


def decode_json(data: bytes, label: str) -> object:
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        fail(f"{label} is not UTF-8")
    try:
        value: object = json.loads(text, object_pairs_hook=_unique_object)
    except DuplicateJsonKeyError:
        fail(f"{label} contains duplicate JSON keys")
    except json.JSONDecodeError:
        fail(f"{label} is not valid JSON")
    return value


def try_decode_json(data: bytes) -> object | None:
    try:
        text = data.decode("utf-8")
        value: object = json.loads(text, object_pairs_hook=_unique_object)
    except (UnicodeDecodeError, DuplicateJsonKeyError, json.JSONDecodeError):
        return None
    return value


def expect_object(value: object, label: str) -> dict[str, object]:
    if not isinstance(value, dict):
        fail(f"{label} must be a JSON object")
    raw = cast("dict[object, object]", value)
    result: dict[str, object] = {}
    for key, item in raw.items():
        if not isinstance(key, str):
            fail(f"{label} keys must be strings")
        result[key] = item
    return result


def expect_array(value: object, label: str) -> list[object]:
    if not isinstance(value, list):
        fail(f"{label} must be a JSON array")
    return list(cast("list[object]", value))


def expect_string(obj: dict[str, object], key: str, label: str) -> str:
    value = obj.get(key)
    if not isinstance(value, str):
        fail(f"{label}.{key} must be a string")
    return value


def expect_int(obj: dict[str, object], key: str, label: str) -> int:
    value = obj.get(key)
    if isinstance(value, bool) or not isinstance(value, int):
        fail(f"{label}.{key} must be an integer")
    return value


def expect_bool(obj: dict[str, object], key: str, label: str) -> bool:
    value = obj.get(key)
    if not isinstance(value, bool):
        fail(f"{label}.{key} must be a boolean")
    return value


def optional_string(obj: dict[str, object], key: str, label: str) -> str | None:
    value = obj.get(key)
    if value is None:
        return None
    if not isinstance(value, str):
        fail(f"{label}.{key} must be a string or null")
    return value
