package source_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testSelectedMissing = "ddd/missing.md"
	testSelectedPresent = "ddd/present.md"
	testOtherMissing    = "other/missing.md"
	testSelectedNew     = "ddd/new.md"
	testGuideEntry      = "guide.md"
)

func TestSelectionMatchesExactSegmentsOnly(t *testing.T) {
	all := source.Selection{}
	assert.True(t, all.Matches("ddd/go.md"))
	assert.True(t, all.Matches("anti-slop.md"))
	selected := source.Selection{Prefix: "ddd/languages"}
	assert.True(t, selected.Matches("ddd/languages/go.md"))
	assert.False(t, selected.Matches("ddd/go.md"))
	assert.False(t, selected.Matches("ddd/languages-extra/go.md"))
	assert.False(t, selected.Matches("anti-slop.md"))
	assert.False(t, selected.Matches("ddd/languages"))
	assert.False(t, selected.Matches("ddd/languagesgo.md"))
}

func TestReconcilePrunesOnlySelectedMissingMembership(t *testing.T) {
	manifest := harness.DefaultManifest()
	manifest.Locations.Rules.Entries = []harness.RelativePath{
		testSelectedMissing, testSelectedPresent, testOtherMissing,
	}
	snapshot := source.Snapshot{
		Entries: []source.EntrySnapshot{
			{Path: testSelectedMissing, Status: source.StatusMissing},
			{Path: testSelectedPresent, Status: source.StatusPresent},
			{Path: testOtherMissing, Status: source.StatusMissing},
		},
		Scan: source.ScanSnapshot{Sources: []source.ScannedSource{
			{Path: testSelectedNew},
			{Path: "other/new.md"},
		}},
	}
	result := source.Reconcile(
		manifest,
		source.CategoryRules,
		snapshot,
		source.Selection{Prefix: "ddd"},
	)
	assert.Equal(t, []harness.RelativePath{testSelectedMissing}, result.Removals)
	assert.Equal(t, []harness.RelativePath{testSelectedPresent, testOtherMissing}, result.ProposedEntries)
	assert.Equal(t, []harness.RelativePath{testSelectedNew}, result.Additions)
	assert.Empty(t, result.Problems)
	require.Len(t, result.Sources, 3)
	assert.Equal(t, harness.RelativePath(testSelectedPresent), result.Sources[0].Path)
	assert.Equal(t, harness.RelativePath(testOtherMissing), result.Sources[1].Path)
	assert.Equal(t, harness.RelativePath(testSelectedNew), result.Sources[2].Path)
}

func TestReconcileReportsCaseCollisionsAndInvalidScannedNames(t *testing.T) {
	assert.Equal(t, []source.Problem{
		{Kind: source.ProblemPathCollision, Path: "guidance/A.md"},
	}, source.MembershipCollisionProblems("guidance", []harness.RelativePath{
		"a.md", "A.md", "a.md",
	}))

	manifest := harness.DefaultManifest()
	manifest.Locations.Rules.Entries = []harness.RelativePath{testGuideEntry}
	snapshot := source.Snapshot{
		Entries: []source.EntrySnapshot{{Path: testGuideEntry, Status: source.StatusPresent}},
		Scan: source.ScanSnapshot{Sources: []source.ScannedSource{
			{Path: "Guide.md"},
			{Path: "bad name.md"},
		}},
	}
	result := source.Reconcile(manifest, source.CategoryRules, snapshot, source.Selection{})
	assert.Equal(t, []source.Problem{
		{Kind: source.ProblemPathCollision, Path: "rules/Guide.md"},
		{Kind: source.ProblemInvalidScanPath, Path: "rules/bad name.md"},
	}, result.Problems)
	assert.Empty(t, result.Additions)
	assert.Equal(t, []harness.RelativePath{testGuideEntry}, result.ProposedEntries)
}
