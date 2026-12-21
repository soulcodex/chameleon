"""Public CLI tests for transition refusal before release-lane side effects."""

from __future__ import annotations

import json
import unittest

from test_lane_fixtures import (
    OTHER_SHA,
    RELEASE_ID,
    base_state,
    create_signed_artifact,
    create_workspace,
    matching_assets,
)
from test_lane_helpers import (
    cleanup_workspace,
    int_value,
    nested_obj,
    publish_args,
    requests,
)


class TransitionRefusalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)
        self.signed_dir, self.signed_name = create_signed_artifact(self.workspace)
        self.all_assets = matching_assets(self.signed_dir)

    def state_with(self, assets: list[dict[str, object]]) -> dict[str, object]:
        state = base_state(assets)
        nested_obj(state, "artifacts", "500")["name"] = self.signed_name
        return state

    def assert_refused_without_writes(
        self,
        name: str,
        state: dict[str, object],
        *,
        allow_no_requests: bool = False,
    ) -> None:
        self.workspace.set_state(state)
        result, outputs = self.workspace.invoke(publish_args(self.signed_dir, False), f"{name}.txt")
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        recorded = requests(self.workspace)
        self.assertTrue(
            all(item["method"] == "GET" for item in recorded)
            or (allow_no_requests and recorded == [])
        )

    def test_asset_conflicts_refuse_before_writes(self) -> None:
        first = dict(self.all_assets[0])
        extra: dict[str, object] = {
            "id": 998,
            "name": "extra.txt",
            "state": "uploaded",
            "size": 1,
            "digest": "sha256:" + "f" * 64,
        }
        cases: dict[str, list[dict[str, object]]] = {
            "extra": [*self.all_assets, extra],
            "duplicate": [*self.all_assets[:1], dict(first, id=999), *self.all_assets[1:]],
            "starter": [dict(first, state="open"), *self.all_assets[1:]],
            "missing-digest": [dict(first, digest=None), *self.all_assets[1:]],
            "different-digest": [dict(first, digest="sha256:" + "d" * 64), *self.all_assets[1:]],
            "different-size": [
                dict(first, size=int_value(first["size"]) + 1),
                *self.all_assets[1:],
            ],
        }
        for name, assets in cases.items():
            with self.subTest(case=name):
                self.assert_refused_without_writes(name, self.state_with(assets))

    def test_tag_source_and_release_drift_refuse_before_writes(self) -> None:
        def base() -> dict[str, object]:
            state = self.state_with([])
            return state

        annotated = base()
        nested_obj(annotated, "tag_refs", "v0.1.0")["type"] = "tag"
        tag_sha = base()
        nested_obj(tag_sha, "tag_refs", "v0.1.0")["sha"] = OTHER_SHA
        main_sha = base()
        nested_obj(main_sha, "main_ref")["sha"] = OTHER_SHA
        release_tag = base()
        nested_obj(release_tag, "releases", str(RELEASE_ID))["tag_name"] = "v0.2.0"
        prerelease = base()
        nested_obj(prerelease, "releases", str(RELEASE_ID))["prerelease"] = True
        published_at = base()
        nested_obj(published_at, "releases", str(RELEASE_ID))["published_at"] = (
            "2026-12-21T00:00:00Z"
        )
        cases = {
            "annotated-tag": annotated,
            "tag-sha": tag_sha,
            "main-sha": main_sha,
            "release-tag": release_tag,
            "prerelease": prerelease,
            "draft-published-at": published_at,
        }
        for name, state in cases.items():
            with self.subTest(case=name):
                self.assert_refused_without_writes(f"drift-{name}", state)

    def test_local_bundle_tamper_refuses_before_any_github_call(self) -> None:
        self.workspace.set_state(self.state_with(self.all_assets))
        (self.signed_dir / "bundle" / "SHA256SUMS").write_bytes(b"tampered\n")
        result, outputs = self.workspace.invoke(publish_args(self.signed_dir, False))
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        self.assertEqual(requests(self.workspace), [])

    def test_identity_drift_refuses_before_writes(self) -> None:
        state = self.state_with(self.all_assets)
        identity_path = self.signed_dir / "identity.json"
        identity = json.loads(identity_path.read_text(encoding="utf-8"))
        identity["producer_run_attempt"] = 9
        identity_path.write_text(json.dumps(identity), encoding="utf-8")
        self.assert_refused_without_writes("identity-attempt", state, allow_no_requests=True)
        self.assertEqual(
            nested_obj(self.workspace.read_state(), "assets")[str(RELEASE_ID)],
            self.all_assets,
        )


if __name__ == "__main__":
    unittest.main()
