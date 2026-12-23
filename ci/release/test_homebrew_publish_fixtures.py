"""Capture builders and CLI runner for Homebrew pull request admission tests."""

from __future__ import annotations

import json
import subprocess
import sys
from pathlib import Path

import homebrew_pr as policy
import homebrew_pr_records as rec
from homebrew_release_state import ReleaseSnapshot
from test_homebrew_publish_specs import (
    BRANCH,
    CANDIDATE_MODE,
    MERGED,
    NEW_FORMULA,
    SNAP,
    SOURCE_SHA,
    TAG,
    AdmitSpec,
    BranchSpec,
    HeadSpec,
    PullSpec,
    ReadbackSpec,
    RunOptions,
    blob_sha,
    pr_payload,
)
from test_process_fixtures import base_env, run_text_process
from test_verifier_fixtures import RELEASE_DIR

PUBLISH_CLI = RELEASE_DIR / "homebrew_publish.py"


def write_json(path: Path, payload: object) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(payload) + "\n", encoding="utf-8")


def write_snapshot_captures(directory: Path, release: ReleaseSnapshot = SNAP) -> None:
    selected = {
        "id": release.release.release_id,
        "tag_name": release.release.tag,
        "draft": release.release.draft,
        "prerelease": release.release.prerelease,
        "immutable": release.release.immutable,
        "published_at": release.release.published_at,
    }
    listed = {
        "id": release.release.release_id,
        "tag_name": release.release.tag,
        "draft": False,
        "prerelease": False,
        "immutable": True,
        "published_at": release.release.published_at,
    }
    assets = [
        {
            "id": asset.asset_id,
            "name": asset.name,
            "state": "uploaded",
            "size": asset.size,
            "digest": asset.digest,
        }
        for asset in release.assets
    ]
    documents = {
        "repository.json": {"id": release.repository_id, "full_name": release.repository},
        "tag-ref.json": {
            "ref": f"refs/tags/{release.release.tag}",
            "object": {"type": "commit", "sha": release.release.source_sha},
        },
        "commit.json": {"sha": release.release.source_sha, "commit": {"message": "fixture"}},
        "release-by-tag.json": selected,
        "release.json": selected,
        "assets.json": assets,
        "releases.json": [[listed]],
    }
    directory.mkdir(parents=True, exist_ok=True)
    for name, document in documents.items():
        write_json(directory / name, document)


def write_candidate_tap(
    tap: Path,
    *,
    content: bytes = NEW_FORMULA,
    mode: int = CANDIDATE_MODE,
    write_formula: bool = True,
) -> None:
    formula_dir = tap / "Formula"
    formula_dir.mkdir(parents=True, exist_ok=True)
    if not write_formula:
        return
    formula = formula_dir / "chameleon.rb"
    formula.write_bytes(content)
    formula.chmod(mode)


def write_main_tap(tap: Path, formula: bytes | None) -> None:
    tap.mkdir(parents=True, exist_ok=True)
    formula_dir = tap / "Formula"
    if formula_dir.exists():
        for child in formula_dir.iterdir():
            child.unlink()
        formula_dir.rmdir()
    if formula is None:
        return
    formula_dir.mkdir()
    path = formula_dir / "chameleon.rb"
    path.write_bytes(formula)
    path.chmod(CANDIDATE_MODE)


def write_branch_refs(captures: Path, branch: str, sha: str | None) -> None:
    items: list[dict[str, object]] = (
        []
        if sha is None
        else [{"ref": f"refs/heads/{branch}", "object": {"type": "commit", "sha": sha}}]
    )
    write_json(captures / "branch-refs.json", items)


def write_main_state(captures: Path, tap_main: Path, main_sha: str, formula: bytes | None) -> None:
    captures.mkdir(parents=True, exist_ok=True)
    write_main_tap(tap_main, formula)
    write_json(
        captures / "main-ref.json",
        {"ref": "refs/heads/main", "object": {"type": "commit", "sha": main_sha}},
    )
    (captures / "main-sha.txt").write_text(f"{main_sha}\n", encoding="ascii")


def _commit_files(
    candidate: bytes, base_present: bool, sha: str | None = None
) -> list[dict[str, object]]:
    return [
        {
            "filename": rec.FORMULA_PATH,
            "status": "modified" if base_present else "added",
            "sha": sha or blob_sha(candidate),
            "previous_filename": None,
        }
    ]


def _write_head(captures: Path, spec: HeadSpec) -> None:
    message = spec.commit_message or policy.commit_message(TAG, SOURCE_SHA, spec.run_url)
    parents = spec.parents if spec.parents is not None else [spec.parent_sha]
    files = (
        _commit_files(spec.candidate, spec.base_present)
        if spec.commit_files is None
        else spec.commit_files
    )
    write_json(
        captures / "head-commit.json",
        {
            "sha": spec.head_sha,
            "commit": {
                "tree": {"sha": "a" * 40},
                "message": message,
            },
            "parents": [{"sha": sha} for sha in parents],
            "files": files,
        },
    )
    (captures / "formula-chameleon.rb").write_bytes(
        spec.candidate if spec.formula_bytes is None else spec.formula_bytes
    )
    write_json(captures / "compare-parent-main.json", {"status": spec.compare_status})


def write_branch_capture(captures: Path, tap_main: Path, spec: BranchSpec | None = None) -> None:
    selected = BranchSpec() if spec is None else spec
    write_main_state(captures, tap_main, selected.main_sha, selected.main_formula)
    write_branch_refs(captures, BRANCH, selected.branch_ref_sha)
    _write_head(captures, selected.head)


def write_admit_capture(captures: Path, tap_main: Path, spec: AdmitSpec | None = None) -> None:
    selected = AdmitSpec() if spec is None else spec
    captures.mkdir(parents=True, exist_ok=True)
    write_main_state(captures, tap_main, selected.main_sha, selected.main_formula)
    write_branch_refs(captures, BRANCH, selected.branch_ref_sha)
    detail = (
        pr_payload(
            PullSpec(
                selected.pr_number,
                head_sha=selected.head.head_sha,
                run_url=selected.head.run_url,
                merge_commit_sha=None if selected.merge_formula is None else MERGED,
            )
        )
        if selected.pr is None
        else pr_payload(selected.pr)
    )
    if selected.pr_payload is not None:
        detail = selected.pr_payload
    write_json(captures / "pr.json", detail)
    files = (
        _commit_files(selected.head.candidate, selected.head.base_present)
        if selected.pr_files is None
        else selected.pr_files
    )
    write_json(captures / "pr-files.json", [files])
    _write_head(captures, selected.head)
    if selected.merge_formula is not None:
        (captures / "merge-formula-chameleon.rb").write_bytes(selected.merge_formula)


def write_readback_capture(
    captures: Path, tap_main: Path, spec: ReadbackSpec | None = None
) -> None:
    selected = ReadbackSpec() if spec is None else spec
    captures.mkdir(parents=True, exist_ok=True)
    write_main_state(captures, tap_main, selected.main_sha, selected.main_formula)
    detail = (
        pr_payload(
            PullSpec(
                selected.pr_number,
                state="closed",
                merged=True,
                head_sha=selected.head_sha,
                run_url=selected.run_url,
                merge_commit_sha=selected.merge_sha,
            )
        )
        if selected.pr_payload is None
        else selected.pr_payload
    )
    write_json(captures / "pr.json", detail)
    (captures / "merge-formula-chameleon.rb").write_bytes(selected.merge_formula)


def run_publish(
    root: Path, options: RunOptions
) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
    output_path = root / "outputs.txt"
    if output_path.exists():
        output_path.unlink()
    arguments = [
        sys.executable,
        "-B",
        str(PUBLISH_CLI),
        "--mode",
        options.mode,
        "--tag",
        options.tag,
        "--sha",
        options.sha,
        "--app-slug",
        options.app_slug,
        "--captures",
        str(options.captures),
        "--outputs",
        str(output_path),
    ]
    optional = {
        "--snapshot-captures": options.snapshot_captures,
        "--candidate-tap": options.candidate_tap,
        "--tap-main": options.tap_main,
        "--pr-number": options.pr_number,
        "--expected-head": options.expected_head,
        "--merge-sha": options.merge_sha,
        "--run-url": options.run_url,
    }
    for flag, value in optional.items():
        if value is not None:
            arguments.extend([flag, str(value)])
    env = base_env(root)
    env["PYTHONDONTWRITEBYTECODE"] = "1"
    result = run_text_process(arguments, env, root)
    outputs: dict[str, str] = {}
    if output_path.exists():
        for line in output_path.read_text(encoding="utf-8").splitlines():
            key, separator, value = line.partition("=")
            if separator:
                outputs[key] = value
    return result, outputs
