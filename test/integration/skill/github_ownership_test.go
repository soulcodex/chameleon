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
	ownershipSchemaCode      = "ownership.schema_invalid"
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
			assert.Empty(t, report.Committed)
			assert.Equal(t, before, f.tree(), "invalid receipt install changed protected tree")
			assertScratchClean(t)
		})
	}
}
