package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	targetComponentPath      = "state-root/skill-profiles"
	targetComponentStageFile = targetComponentPath + "/work/skills-owned.json"
	targetSymlinkSentinel    = "state-root/real-profiles/sentinel.txt"
	targetCaseSentinel       = "state-root/Skill-Profiles/sentinel.txt"
	targetSymlinkCode        = "skill.target_symlink"
	targetNotDirectoryCode   = "skill.target_not_directory"
	targetCaseCollisionCode  = "skill.target_case_collision"
)

func TestSkillSyncRejectsUnsafeTargetComponentsWithoutWrites(t *testing.T) {
	cases := []struct {
		name     string
		wantCode string
		setup    func(t *testing.T, f *fixture)
	}{
		{
			name:     "intermediate symlink",
			wantCode: targetSymlinkCode,
			setup: func(t *testing.T, f *fixture) {
				t.Helper()
				f.write(targetSymlinkSentinel, "SYMLINK_TARGET_SENTINEL\n")
				require.NoError(t, os.Symlink("real-profiles", filepath.Join(f.root, filepath.FromSlash(targetComponentPath))))
			},
		},
		{
			name:     "file in path",
			wantCode: targetNotDirectoryCode,
			setup: func(t *testing.T, f *fixture) {
				t.Helper()
				f.writeMode(targetComponentPath, "FILE_IN_PATH_SENTINEL\n", testSecretMode)
			},
		},
		{
			name:     "case-only collision",
			wantCode: targetCaseCollisionCode,
			setup: func(t *testing.T, f *fixture) {
				t.Helper()
				f.write(targetCaseSentinel, "CASE_COLLISION_SENTINEL\n")
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncConflictFixture(t)
			testCase.setup(t, f)
			before := f.tree()
			report, err := f.syncSkill(syncWorkProfile, false)
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "unsafe target sync report=%#v", report)
			matched := false
			for _, finding := range report.Conflicts {
				if finding.Code == testCase.wantCode {
					matched = true
					assert.Equal(t, targetComponentPath, finding.Path, "unsafe target finding=%#v", finding)
				}
			}
			assert.True(t, matched, testConflictFormat, report.Conflicts)
			assert.Empty(t, report.Committed)
			assert.Equal(t, before, f.tree(), "unsafe target refusal changed tree")
		})
	}
}

func TestSkillSyncRejectsInvalidStageReceiptWithoutWrites(t *testing.T) {
	stageReceiptCases := []struct {
		name     string
		content  string
		wantCode string
	}{
		{
			name:     "malformed JSON",
			content:  "{",
			wantCode: ownershipInvalidJSONCode,
		},
		{
			name:     "schema-valid semantic case-colliding files",
			content:  `{"schema_version":1,"root":"` + invalidOwnershipRoot + `","entries":[{"scope":"shared","id":"a","target":"skills/shared/a","declaration_sha256":"` + testHashA + `","content_sha256":"` + testHashB + `","files":["docs/` + ownershipSecretMarker + `.md","docs/ownership_secret_marker.md"]}]}` + "\n",
			wantCode: ownershipInvalidFileCode,
		},
	}
	for _, testCase := range stageReceiptCases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncConflictFixture(t)
			f.writeMode(targetComponentStageFile, testCase.content, testFileMode)
			stagePayload := targetComponentPath + "/work/skills/" + syncSharedToolID + "/SKILL.md"
			f.writeMode(stagePayload, syncToolMD, testFileMode)
			before := f.tree()
			report, err := f.syncSkill(syncWorkProfile, false)
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "invalid stage receipt sync report=%#v", report)
			matched := false
			for _, finding := range report.Conflicts {
				if finding.Code == testCase.wantCode {
					matched = true
					assert.Equal(t, targetComponentStageFile, finding.Path, "stage receipt finding=%#v", finding)
				}
			}
			assert.True(t, matched, testConflictFormat, report.Conflicts)
			assert.Empty(t, report.Committed)
			assert.Equal(t, before, f.tree(), "invalid stage receipt refusal changed tree")
			assert.Equal(t, testCase.content, f.read(targetComponentStageFile))
			assert.Equal(t, syncToolMD, f.read(stagePayload))
		})
	}
}
