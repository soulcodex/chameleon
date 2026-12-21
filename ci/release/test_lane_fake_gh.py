"""Stateful fake native gh API script for release-lane CLI tests."""

from __future__ import annotations

import os
from pathlib import Path

FAKE_GH_SCRIPT = """#!/usr/bin/env python3
import hashlib
import json
import os
import sys
import urllib.parse
from pathlib import Path

state_path = Path(__file__).resolve().parents[1] / "state.json"
if os.environ.get("GH_TOKEN") != "fixture-auth-value":
    print("gh: synthetic token mismatch", file=sys.stderr)
    sys.exit(1)
if os.environ.get("GH_HOST") != "github.com":
    print("gh: unexpected GH_HOST", file=sys.stderr)
    sys.exit(1)

args = sys.argv[1:]
if not args or args[0] != "api":
    print("gh: expected api command", file=sys.stderr)
    sys.exit(2)
method = "GET"
endpoint = ""
input_path = None
fields = []
headers = []
silent = False
hostname = None
index = 1
while index < len(args):
    item = args[index]
    if item in ("--method", "--hostname", "--input", "--field", "--header"):
        value = args[index + 1]
        index += 2
        if item == "--method":
            method = value
        elif item == "--hostname":
            hostname = value
        elif item == "--input":
            input_path = Path(value)
        elif item == "--field":
            fields.append(value)
        else:
            headers.append(value)
    elif item == "--silent":
        silent = True
        index += 1
    else:
        endpoint = item
        index += 1
if hostname != "github.com":
    print("gh: missing explicit github.com hostname", file=sys.stderr)
    sys.exit(1)
if "X-GitHub-Api-Version: 2026-03-10" not in headers:
    print("gh: missing explicit API version", file=sys.stderr)
    sys.exit(1)

def load_state():
    return json.loads(state_path.read_text(encoding="utf-8"))

def save_state(state):
    state_path.write_text(json.dumps(state, indent=2, sort_keys=True) + "\\n", encoding="utf-8")

def die(message):
    print("gh: " + message, file=sys.stderr)
    sys.exit(1)

state = load_state()
record = {"method": method, "endpoint": endpoint, "fields": fields}
parsed = urllib.parse.urlparse(endpoint)
parts = [part for part in parsed.path.strip("/").split("/") if part]
query = urllib.parse.parse_qs(parsed.query)

if method == "POST" and endpoint.startswith("https://uploads.github.com/"):
    if (
        parts[:4] != ["repos", "soulcodex", "chameleon", "releases"]
        or len(parts) != 6
        or parts[5] != "assets"
    ):
        die("unexpected upload endpoint")
    release_id = parts[4]
    name = query.get("name", [""])[0]
    if input_path is None or not input_path.is_file():
        die("upload input missing")
    data = input_path.read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    record.update({"release_id": release_id, "asset": name, "size": len(data), "sha256": digest})
    failure = state.get("fail_upload")
    if failure and failure.get("name") == name and failure.get("remaining", 0) > 0:
        failure["remaining"] -= 1
        state["requests"].append(record)
        save_state(state)
        die("simulated upload failure")
    assets = state["assets"].setdefault(release_id, [])
    if any(asset["name"] == name for asset in assets):
        die("asset name already exists")
    asset_id = state["next_asset_id"]
    state["next_asset_id"] = asset_id + 1
    asset = {
        "id": asset_id,
        "name": name,
        "state": "uploaded",
        "size": len(data),
        "digest": "sha256:" + digest,
    }
    assets.append(asset)
    state["requests"].append(record)
    save_state(state)
    if not silent:
        print(json.dumps(asset))
    sys.exit(0)

if endpoint in ("repos/soulcodex/chameleon", "/repos/soulcodex/chameleon"):
    state["requests"].append(record)
    save_state(state)
    print(json.dumps(state["repo"]))
    sys.exit(0)

if endpoint.startswith(
    ("repos/soulcodex/chameleon/git/ref/", "/repos/soulcodex/chameleon/git/ref/")
):
    suffix = endpoint.split("/git/ref/", 1)[1]
    if suffix == "heads/main":
        target = state["main_ref"]
    else:
        target = state["tag_refs"].get(suffix.removeprefix("tags/"))
    if target is None:
        die("unknown ref")
    state["requests"].append(record)
    save_state(state)
    payload = {"ref": "refs/" + suffix, "object": {"type": target["type"], "sha": target["sha"]}}
    print(json.dumps(payload))
    sys.exit(0)

if parts[:4] == ["repos", "soulcodex", "chameleon", "releases"]:
    release_id = parts[4]
    if len(parts) == 6 and parts[5] == "assets":
        state["requests"].append(record)
        save_state(state)
        print(json.dumps(state["assets"].get(release_id, [])))
        sys.exit(0)
    if len(parts) == 5 and method == "GET":
        release = state["releases"].get(release_id)
        if release is None:
            die("unknown release")
        state["requests"].append(record)
        save_state(state)
        print(json.dumps(release))
        sys.exit(0)
    if len(parts) == 5 and method == "PATCH":
        if fields != ["draft=false"]:
            die("unexpected release patch fields")
        release = state["releases"].get(release_id)
        if release is None:
            die("unknown release")
        release["draft"] = False
        release["published_at"] = "2026-12-21T00:00:00Z"
        record["release_id"] = release_id
        state["requests"].append(record)
        save_state(state)
        if not silent:
            print(json.dumps(release))
        sys.exit(0)

if parts[:5] == ["repos", "soulcodex", "chameleon", "actions", "artifacts"] and len(parts) == 6:
    artifact = state["artifacts"].get(parts[5])
    if artifact is None:
        die("unknown artifact")
    state["requests"].append(record)
    save_state(state)
    print(json.dumps(artifact))
    sys.exit(0)

if (
    parts[:5] == ["repos", "soulcodex", "chameleon", "actions", "runs"]
    and len(parts) == 8
    and parts[6] == "attempts"
):
    run = state["runs"].get(parts[5], {}).get(parts[7])
    if run is None:
        die("unknown run attempt")
    state["requests"].append(record)
    save_state(state)
    print(json.dumps(run))
    sys.exit(0)

die("unsupported endpoint: " + endpoint)
"""


def write_fake_gh(directory: Path) -> Path:
    directory.mkdir(parents=True, exist_ok=True)
    script = directory / "gh"
    script.write_text(FAKE_GH_SCRIPT, encoding="utf-8")
    script.chmod(0o755)
    return script


def require_state_file() -> str:
    path = os.environ.get("FAKE_GH_STATE", "")
    if not path:
        raise RuntimeError("FAKE_GH_STATE is required for fake gh tests")
    return path
