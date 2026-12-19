package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	moveAliasManifest = `# keep alias move comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
      work: {path: work-root}
    profiles:
      default: {scopes: [shared]}
    entries:
      - id: review
        scope: shared
        enabled: true
        source:
          type: local
          path: &review_source review
  adapters:
    folder: adapters
    entries:
      - id: opencode
        path: *review_source
mcp:
  servers: []
`
	moveCodeLink      = "skill.move_link"
	moveCodeAlias     = "skill.manifest_alias"
	moveCodeCollision = "skill.move_path_collision"
	moveCodeTarget    = "skill.move_target_exists"
	moveCodeScope     = "skill.scope_missing"
	movementEmptyDir  = "skills/work-root/review"
)

func TestLocalMoveRefusesNeighborLinkAndAliasesWithoutWrites(t *testing.T) {
	neighbor := newFixture(t)
	neighbor.writeMode(testManifestFile, localMoveManifest, testManifestMode)
	neighbor.write(testReviewMainPath, localMoveBody)
	neighbor.write("skills/shared/shared-note.txt", "neighbor\n")
	neighbor.symlink("../../shared-note.txt", "skills/shared/review/docs/neighbor.txt")
	report, err := neighbor.declare(testReviewID, testSharedScope, localMoveSource, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare neighbor report=%#v", report)
	beforeNeighbor := neighbor.tree()
	report, err = neighbor.moveSkill(skillapp.MoveRequest{
		Key: localMoveKey, Scope: testSharedScope, Path: "moved-review",
	})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "neighbor link move report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, moveCodeLink), testConflictFormat, report.Conflicts)
	assert.Equal(t, beforeNeighbor, neighbor.tree(), "neighbor link refusal changed tree")

	aliased := newFixture(t)
	aliased.writeMode(testManifestFile, moveAliasManifest, testManifestMode)
	aliased.write(testReviewMainPath, localMoveBody)
	lockReport, err := aliased.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), "alias fixture lock report=%#v", lockReport)
	beforeAlias := aliased.tree()
	report, err = aliased.moveSkill(skillapp.MoveRequest{
		Key: localMoveKey, Scope: remoteWorkScope, Path: localMoveNested,
	})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "alias move report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, moveCodeAlias), testConflictFormat, report.Conflicts)
	assert.Equal(t, beforeAlias, aliased.tree(), "alias refusal changed tree")
}

const moveEscapePath = "../escape"

func TestLocalMoveRefusesTargetOverlapCollisionAndSelectedPathsWithoutWrites(t *testing.T) {
	cases := []struct {
		name     string
		request  skillapp.MoveRequest
		wantCode string
		setup    func(t *testing.T, f *fixture)
	}{
		{
			name:     "occupied empty target",
			request:  skillapp.MoveRequest{Key: localMoveKey, Scope: remoteWorkScope},
			wantCode: moveCodeTarget,
			setup: func(t *testing.T, f *fixture) {
				require.NoError(t, os.MkdirAll(filepath.Join(f.root, filepath.FromSlash(movementEmptyDir)), 0o755))
			},
		},
		{
			name: "target inside source",
			request: skillapp.MoveRequest{
				Key: localMoveKey, Scope: testSharedScope, Path: "review/nested",
			},
			wantCode: moveCodeCollision,
		},
		{
			name: "declared path collision",
			request: skillapp.MoveRequest{
				Key: localMoveKey, Scope: testSharedScope, Path: localMoveOtherID,
			},
			wantCode: moveCodeCollision,
		},
		{
			name: "declared case collision",
			request: skillapp.MoveRequest{
				Key: localMoveKey, Scope: testSharedScope, Path: "OTHER",
			},
			wantCode: moveCodeCollision,
		},
		{
			name: "undeclared target scope",
			request: skillapp.MoveRequest{
				Key: localMoveKey, Scope: "absent-scope",
			},
			wantCode: moveCodeScope,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := prepareLocalMoveConflictFixture(t)
			if testCase.setup != nil {
				testCase.setup(t, f)
			}
			before := f.tree()
			report, err := f.moveSkill(testCase.request)
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "move accepted: %#v", report)
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode), testConflictFormat, report.Conflicts)
			assert.Equal(t, before, f.tree(), "rejected move changed tree")
		})
	}
	invalid := prepareLocalMoveConflictFixture(t)
	before := invalid.tree()
	for _, check := range []struct {
		request skillapp.MoveRequest
		wantErr error
	}{
		{skillapp.MoveRequest{Key: "bad", Scope: remoteWorkScope}, skillapp.ErrSkillKey},
		{skillapp.MoveRequest{Key: localMoveKey, Scope: testBadProfileID}, skillapp.ErrMoveScope},
		{skillapp.MoveRequest{Key: localMoveKey, Scope: remoteWorkScope, Path: moveEscapePath}, skillapp.ErrSkillPath},
		{skillapp.MoveRequest{Key: localMoveKey, Scope: remoteWorkScope, Destination: moveEscapePath}, skillapp.ErrDestination},
	} {
		_, err := invalid.moveSkill(check.request)
		assert.ErrorIs(t, err, check.wantErr, "request=%#v", check.request)
	}
	assert.Equal(t, before, invalid.tree(), "invalid move invocation changed tree")
}

func prepareLocalMoveConflictFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	f.writeMode(testManifestFile, localMoveManifest, testManifestMode)
	f.write(testReviewMainPath, localMoveBody)
	f.write(localMoveOtherPath, localMoveOtherMD)
	for _, item := range []struct{ id, path string }{
		{testReviewID, localMoveSource},
		{localMoveOtherID, localMoveOtherID},
	} {
		report, err := f.declare(item.id, testSharedScope, item.path, "", false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "declare %s report=%#v", item.id, report)
	}
	return f
}
