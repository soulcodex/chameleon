package guidance_test

import (
	"errors"
	"testing"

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
			if err != nil {
				t.Fatalf("ParseRuleTarget() error = %v", err)
			}
			if target.RelativePath != testCase.wantEntry {
				t.Fatalf("RelativePath = %q, want %q", target.RelativePath, testCase.wantEntry)
			}
			if source := target.SourcePath(testCase.folder); source != testCase.wantSource {
				t.Fatalf("SourcePath() = %q, want %q", source, testCase.wantSource)
			}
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
		if _, err := guidance.ParseRuleTarget(testCase.leaf, testCase.nesting); !errors.Is(err, testCase.wantErr) {
			t.Fatalf("ParseRuleTarget(%q, %q) error = %v, want %v", testCase.leaf, testCase.nesting, err, testCase.wantErr)
		}
	}
}

func TestRuleSelectionMatchesOnlySelectedSubtree(t *testing.T) {
	all, err := guidance.ParseRuleSelection("")
	if err != nil || !all.Matches("ddd/go.md") || !all.Matches("anti-slop.md") {
		t.Fatalf("root selection = %#v err=%v", all, err)
	}
	selected, err := guidance.ParseRuleSelection("ddd.languages")
	if err != nil {
		t.Fatalf("ParseRuleSelection() error = %v", err)
	}
	if !selected.Matches("ddd/languages/go.md") || selected.Matches("ddd/go.md") ||
		selected.Matches("ddd/languages-extra/go.md") || selected.Matches("anti-slop.md") {
		t.Fatalf("selection matched unexpected paths: %#v", selected)
	}
	for _, invalid := range []string{"ddd..go", "..", "DDD", "ddd/go"} {
		if _, err := guidance.ParseRuleSelection(invalid); !errors.Is(err, guidance.ErrRulePath) {
			t.Fatalf("ParseRuleSelection(%q) error = %v, want %v", invalid, err, guidance.ErrRulePath)
		}
	}
}
