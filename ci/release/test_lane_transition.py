"""Public CLI tests for ID-bound attachment, retry, and publication transitions."""

from __future__ import annotations

import json
import unittest

from test_lane_fixtures import (
    RELEASE_ID,
    RUN_ID,
    SIGNED_FILES,
    base_state,
    create_signed_artifact,
    create_workspace,
    matching_assets,
)
from test_lane_helpers import (
    cleanup_workspace,
    clone_state,
    int_value,
    nested_obj,
    object_list,
    publish_args,
    requests,
)


class TransitionSetup(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)
        self.signed_dir, self.signed_name = create_signed_artifact(self.workspace)
        self.identity = json.loads((self.signed_dir / "identity.json").read_text(encoding="utf-8"))
        self.all_assets = matching_assets(self.signed_dir)
        self.sorted_names = sorted(SIGNED_FILES)

    def state_with_assets(self, assets: list[dict[str, object]]) -> dict[str, object]:
        state = base_state(assets)
        nested_obj(state, "artifacts", "500")["name"] = self.signed_name
        return state

    def asset_map(self, state: dict[str, object]) -> dict[str, dict[str, object]]:
        assets = object_list(nested_obj(state, "assets")[str(RELEASE_ID)])
        return {str(asset["name"]): asset for asset in assets}


class AttachAndRetryTests(TransitionSetup):
    def test_prepare_attaches_only_missing_assets_and_stays_draft(self) -> None:
        existing = matching_assets(self.signed_dir, self.sorted_names[:2])
        self.workspace.set_state(self.state_with_assets(existing))
        result, outputs = self.workspace.invoke(publish_args(self.signed_dir, False))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            outputs,
            {
                "published": "false",
                "noop": "false",
                "release_id": str(RELEASE_ID),
                "signed_artifact_id": "500",
                "source_run_id": str(RUN_ID),
            },
        )
        after = self.workspace.read_state()
        release = nested_obj(after, "releases", str(RELEASE_ID))
        self.assertTrue(release["draft"])
        self.assertIsNone(release["published_at"])
        assets = self.asset_map(after)
        self.assertEqual(set(assets), set(self.sorted_names))
        for prior in existing:
            prior_name = str(prior["name"])
            self.assertEqual(assets[prior_name]["id"], prior["id"])
            self.assertEqual(assets[prior_name]["digest"], prior["digest"])
        recorded = requests(self.workspace)
        uploads = [item for item in recorded if item["method"] == "POST"]
        self.assertEqual(sorted(str(item["asset"]) for item in uploads), self.sorted_names[2:])
        self.assertFalse(any(item["method"] == "PATCH" for item in recorded))
        for upload in uploads:
            upload_name = str(upload["asset"])
            record = self.identity["files"][upload_name]
            self.assertEqual(upload["size"], record["size"])
            self.assertEqual(upload["sha256"], record["sha256"])

    def test_partial_upload_failure_retains_draft_and_retry_skips_existing(self) -> None:
        state = self.state_with_assets([])
        failed_name = self.sorted_names[1]
        state["fail_upload"] = {"name": failed_name, "remaining": 1}
        self.workspace.set_state(state)
        failed, outputs = self.workspace.invoke(publish_args(self.signed_dir, True))
        self.assertNotEqual(failed.returncode, 0)
        self.assertEqual(outputs, {})
        self.assertNotIn("Traceback", failed.stderr)
        for expected in (
            f"release_id={RELEASE_ID}",
            "signed_artifact_id=500",
            f"source_run_id={RUN_ID}",
            f"asset={failed_name}",
        ):
            self.assertIn(expected, failed.stderr)
        midway = self.workspace.read_state()
        release = nested_obj(midway, "releases", str(RELEASE_ID))
        self.assertTrue(release["draft"])
        self.assertIsNone(release["published_at"])
        uploaded = self.asset_map(midway)
        self.assertEqual(set(uploaded), {self.sorted_names[0]})
        first_id = uploaded[self.sorted_names[0]]["id"]
        first_digest = uploaded[self.sorted_names[0]]["digest"]
        before_retry = len(requests(self.workspace))
        self.assertFalse(any(item["method"] == "PATCH" for item in requests(self.workspace)))

        midway["fail_upload"] = None
        self.workspace.set_state(midway)
        retried, outputs = self.workspace.invoke(publish_args(self.signed_dir, True), "retry.txt")
        self.assertEqual(retried.returncode, 0, retried.stderr)
        self.assertEqual(outputs["published"], "true")
        self.assertEqual(outputs["noop"], "false")
        final = self.workspace.read_state()
        release = nested_obj(final, "releases", str(RELEASE_ID))
        self.assertFalse(release["draft"])
        self.assertIsNotNone(release["published_at"])
        assets = self.asset_map(final)
        self.assertEqual(set(assets), set(self.sorted_names))
        self.assertEqual(assets[self.sorted_names[0]]["id"], first_id)
        self.assertEqual(assets[self.sorted_names[0]]["digest"], first_digest)
        new_requests = requests(self.workspace)[before_retry:]
        retry_uploads = [item for item in new_requests if item["method"] == "POST"]
        self.assertEqual(
            sorted(str(item["asset"]) for item in retry_uploads), self.sorted_names[1:]
        )
        patches = [item for item in new_requests if item["method"] == "PATCH"]
        self.assertEqual(len(patches), 1)
        self.assertEqual(patches[0]["fields"], ["draft=false"])
        self.assertEqual(patches[0]["release_id"], str(RELEASE_ID))

    def test_publish_with_exact_existing_assets_patches_same_id_only(self) -> None:
        self.workspace.set_state(self.state_with_assets(self.all_assets))
        result, outputs = self.workspace.invoke(publish_args(self.signed_dir, True))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["published"], "true")
        self.assertEqual(outputs["noop"], "false")
        after = self.workspace.read_state()
        release = nested_obj(after, "releases", str(RELEASE_ID))
        self.assertFalse(release["draft"])
        self.assertIsNotNone(release["published_at"])
        self.assertEqual(set(nested_obj(after, "releases")), {str(RELEASE_ID)})
        assets = list(self.asset_map(after).values())
        self.assertEqual(
            sorted(int_value(asset["id"]) for asset in assets),
            sorted(int_value(asset["id"]) for asset in self.all_assets),
        )
        recorded = requests(self.workspace)
        self.assertFalse(any(item["method"] == "POST" for item in recorded))
        patches = [item for item in recorded if item["method"] == "PATCH"]
        self.assertEqual(len(patches), 1)
        self.assertEqual(patches[0]["fields"], ["draft=false"])
        self.assertEqual(patches[0]["release_id"], str(RELEASE_ID))


class PublishedNoopTests(TransitionSetup):
    def test_published_same_identity_is_noop_and_drift_stops(self) -> None:
        published = self.state_with_assets(self.all_assets)
        nested_obj(published, "releases", str(RELEASE_ID)).update(
            {"draft": False, "published_at": "2026-12-21T00:00:00Z"}
        )
        self.workspace.set_state(published)
        result, outputs = self.workspace.invoke(publish_args(self.signed_dir, True))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["published"], "true")
        self.assertEqual(outputs["noop"], "true")
        self.assertEqual(outputs["release_id"], str(RELEASE_ID))
        self.assertEqual({item["method"] for item in requests(self.workspace)}, {"GET"})
        self.assertEqual(self.workspace.read_state()["assets"], published["assets"])

        cases: dict[str, dict[str, object]] = {}

        def mutated(**changes: object) -> dict[str, object]:
            state = clone_state(published)
            for key, value in changes.items():
                if key == "assets":
                    nested_obj(state, "assets")[str(RELEASE_ID)] = value
                elif key == "tag_sha":
                    nested_obj(state, "tag_refs", "v0.1.0")["sha"] = value
                elif key == "main_sha":
                    nested_obj(state, "main_ref")["sha"] = value
                else:
                    nested_obj(state, "releases", str(RELEASE_ID))[key] = value
            return state

        extra = {
            "id": 999,
            "name": "extra.txt",
            "state": "uploaded",
            "size": 1,
            "digest": "sha256:" + "d" * 64,
        }
        changed = [dict(asset) for asset in self.all_assets]
        changed[0]["digest"] = "sha256:" + "e" * 64
        cases["missing-asset"] = mutated(assets=self.all_assets[:-1])
        cases["extra-asset"] = mutated(assets=[*self.all_assets, extra])
        cases["changed-digest"] = mutated(assets=changed)
        cases["missing-published-at"] = mutated(published_at=None)
        cases["tag-sha"] = mutated(tag_sha="2" * 40)
        cases["main-sha"] = mutated(main_sha="2" * 40)
        for name, state in cases.items():
            with self.subTest(case=name):
                self.workspace.set_state(state)
                result, outputs = self.workspace.invoke(
                    publish_args(self.signed_dir, True), f"{name}.txt"
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
                self.assertTrue(all(item["method"] == "GET" for item in requests(self.workspace)))


if __name__ == "__main__":
    unittest.main()
