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
	ownershipInvalidJSONCode = "ownership.invalid_json"
	ownershipDuplicateCode   = "ownership.duplicate_key"
	ownershipSchemaCode      = "ownership.schema_invalid"
	ownershipInvalidFileCode = "ownership.invalid_file_path"
	ownershipSecretMarker    = "OWNERSHIP_SECRET_MARKER"
	invalidOwnershipRoot     = "/tmp/harness"
)

type invalidOwnershipCase struct {
	name     string
	content  string
	wantCode string
}

func invalidOwnershipCases() []invalidOwnershipCase {
	return []invalidOwnershipCase{
		{name: "malformed JSON", content: "{", wantCode: ownershipInvalidJSONCode},
		{
			name:     "unknown version",
			content:  `{"schema_version":2,"root":"` + invalidOwnershipRoot + `","entries":[]}` + "\n",
			wantCode: ownershipSchemaCode,
		},
		{
			name:     "unknown field",
			content:  `{"schema_version":1,"root":"` + invalidOwnershipRoot + `","entries":[],"extra":true}` + "\n",
			wantCode: ownershipSchemaCode,
		},
		{
			name:     "escaped nested duplicate key",
			content:  `{"schema_version":1,"root":"` + invalidOwnershipRoot + `","entries":[{"scope":"shared","id":"a","target":"skills/shared/a","declaration_sha256":"` + testHashA + `","content_sha256":"` + testHashB + `","files":["SKILL.md"],"\u0066iles":["` + ownershipSecretMarker + `"]}]}` + "\n",
			wantCode: ownershipDuplicateCode,
		},
		{
			name:     "invalid UTF-8",
			content:  "{\"schema_version\":1,\"root\":\"/tmp/" + ownershipSecretMarker + "\xff\",\"entries\":[]}\n",
			wantCode: ownershipInvalidJSONCode,
		},
		{
			name:     "trailing input",
			content:  `{"schema_version":1,"root":"` + invalidOwnershipRoot + `","entries":[]} "` + ownershipSecretMarker + `"` + "\n",
			wantCode: ownershipInvalidJSONCode,
		},
		{
			name:     "semantic case-colliding files",
			content:  `{"schema_version":1,"root":"` + invalidOwnershipRoot + `","entries":[{"scope":"shared","id":"a","target":"skills/shared/a","declaration_sha256":"` + testHashA + `","content_sha256":"` + testHashB + `","files":["docs/` + ownershipSecretMarker + `.md","docs/ownership_secret_marker.md"]}]}` + "\n",
			wantCode: ownershipInvalidFileCode,
		},
	}
}

func TestRestoreConsumerRefusesMalformedAndUnknownOwnershipReceipt(t *testing.T) {
	for _, testCase := range invalidOwnershipCases() {
		t.Run(testCase.name, func(t *testing.T) {
			f, g := newGitHubManifestFixture(t)
			installFixtureSkill(t, f, g, installedPayloadFiles())
			f.write(fixtureOwnershipPath, testCase.content)
			require.NoError(t, os.RemoveAll(filepath.Join(f.root, fixtureInstalledDir)))
			before := f.tree()
			report, err := f.restoreLocked(skillapp.RestoreRequest{})
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "restore accepted invalid ownership receipt: %#v", report)
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode), testConflictFormat, report.Conflicts)
			for _, finding := range report.Conflicts {
				assert.NotContains(t, finding.Message, ownershipSecretMarker)
				assert.NotContains(t, finding.Fix, ownershipSecretMarker)
			}
			assert.Empty(t, report.Committed)
			assert.Equal(t, before, f.tree(), "invalid receipt restore changed protected tree")
			assert.Equal(t, testCase.content, f.read(fixtureOwnershipPath))
			assertScratchClean(t)
		})
	}
}

func TestInstallConsumerRefusesMalformedAndUnknownOwnershipReceipt(t *testing.T) {
	for _, testCase := range invalidOwnershipCases() {
		t.Run(testCase.name, func(t *testing.T) {
			f, g := newGitHubManifestFixture(t)
			f.write(fixtureOwnershipPath, testCase.content)
			g.addCommitRef(fixtureCommitA, fixtureTreeA, installedPayloadFiles())
			before := f.tree()
			report, err := f.installRemote(skillapp.InstallRequest{
				Source: fixtureRepoURL, Scope: testSharedScope,
			})
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "install accepted invalid ownership receipt: %#v", report)
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode), testConflictFormat, report.Conflicts)
			for _, finding := range report.Conflicts {
				assert.NotContains(t, finding.Message, ownershipSecretMarker)
				assert.NotContains(t, finding.Fix, ownershipSecretMarker)
			}
			assert.Empty(t, report.Committed)
			assert.Equal(t, before, f.tree(), "invalid receipt install changed protected tree")
			assertScratchClean(t)
		})
	}
}
