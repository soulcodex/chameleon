package guidance_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testLeafName       = "anti-slop"
	testLeafEntry      = "anti-slop.md"
	testRulesEntry     = "rules/anti-slop.md"
	testGoName         = "go"
	testNesting        = "ddd"
	testNestedEntry    = "ddd/go.md"
	testNestedSource   = "rules/ddd/go.md"
	testCustomFolder   = harness.Folder("guidance")
	testCustomEntry    = "go.md"
	testDeepNesting    = "ddd.languages"
	testDeepEntry      = "ddd/languages/go.md"
	testDeepSource     = "guidance/ddd/languages/go.md"
	testSegmentLiteral = "rules"
)

func TestRuleTargetResolvesContainerAndNestingOnce(t *testing.T) {
	testCases := []struct {
		name       string
		leaf       string
		nesting    string
		folder     harness.Folder
		wantSource harness.ResourcePath
		wantEntry  harness.RelativePath
	}{
		{name: "default leaf", leaf: testLeafName, folder: harness.DefaultRulesFolder, wantSource: testRulesEntry, wantEntry: testLeafEntry},
		{name: "custom leaf", leaf: testGoName, folder: testCustomFolder, wantSource: "guidance/go.md", wantEntry: testCustomEntry},
		{name: "nested default", leaf: testGoName, nesting: testNesting, folder: harness.DefaultRulesFolder, wantSource: testNestedSource, wantEntry: testNestedEntry},
		{name: "deep custom", leaf: testGoName, nesting: testDeepNesting, folder: testCustomFolder, wantSource: testDeepSource, wantEntry: testDeepEntry},
		{name: "literal container named segment", leaf: testGoName, nesting: testSegmentLiteral, folder: harness.DefaultRulesFolder, wantSource: "rules/rules/go.md", wantEntry: "rules/go.md"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			target, err := guidance.ParseRuleTarget(testCase.leaf, testCase.nesting)
			require.NoError(t, err)
			assert.Equal(t, testCase.wantEntry, target.RelativePath)
			assert.Equal(t, testCase.wantSource, target.SourcePath(testCase.folder))
		})
	}
}

func TestRuleTargetRejectsUnsafeOrReservedNamesAndNesting(t *testing.T) {
	invalidTargets := []struct {
		leaf    string
		nesting string
		wantErr error
	}{
		{leaf: "", wantErr: guidance.ErrRuleName},
		{leaf: "Anti-Slop", wantErr: guidance.ErrRuleName},
		{leaf: testLeafEntry, wantErr: guidance.ErrRuleName},
		{leaf: "index", wantErr: guidance.ErrRuleName},
		{leaf: "log", wantErr: guidance.ErrRuleName},
		{leaf: "1go", wantErr: guidance.ErrRuleName},
		{leaf: "go", nesting: "..", wantErr: guidance.ErrRulePath},
		{leaf: "go", nesting: ".ddd", wantErr: guidance.ErrRulePath},
		{leaf: "go", nesting: "ddd.", wantErr: guidance.ErrRulePath},
		{leaf: "go", nesting: "ddd..go", wantErr: guidance.ErrRulePath},
		{leaf: "go", nesting: "ddd/go", wantErr: guidance.ErrRulePath},
		{leaf: "go", nesting: "DDD", wantErr: guidance.ErrRulePath},
	}
	for _, testCase := range invalidTargets {
		_, err := guidance.ParseRuleTarget(testCase.leaf, testCase.nesting)
		assert.True(t, errors.Is(err, testCase.wantErr), "ParseRuleTarget(%q, %q) error = %v, want %v", testCase.leaf, testCase.nesting, err, testCase.wantErr)
	}
}

func TestRuleSelectionMatchesOnlySelectedSubtree(t *testing.T) {
	all, err := guidance.ParseRuleSelection("")
	require.NoError(t, err)
	assert.True(t, all.Matches("ddd/go.md"))
	assert.True(t, all.Matches("anti-slop.md"))
	selected, err := guidance.ParseRuleSelection("ddd.languages")
	require.NoError(t, err)
	assert.True(t, selected.Matches("ddd/languages/go.md"))
	assert.False(t, selected.Matches("ddd/go.md"))
	assert.False(t, selected.Matches("ddd/languages-extra/go.md"))
	assert.False(t, selected.Matches("anti-slop.md"))
	for _, invalid := range []string{"ddd..go", "..", "DDD", "ddd/go"} {
		_, err := guidance.ParseRuleSelection(invalid)
		assert.True(t, errors.Is(err, guidance.ErrRulePath), "ParseRuleSelection(%q) error = %v, want %v", invalid, err, guidance.ErrRulePath)
	}
}
