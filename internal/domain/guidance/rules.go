package guidance

import (
	"errors"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var (
	// ErrRuleName reports an unsafe or reserved rule leaf name.
	ErrRuleName = errors.New("rule name must be a lower-case portable identifier without extension or reserved control name")
	// ErrRulePath reports an unsafe dotted directory nesting value.
	ErrRulePath = errors.New("rule path must contain dot-separated lower-case portable directory segments")
)

// RuleTarget is one container-relative rule source selected by a leaf name and directory nesting.
type RuleTarget struct {
	RelativePath harness.RelativePath
}

// ParseRuleTarget maps a positional leaf stem and dotted directory nesting to one relative source path.
func ParseRuleTarget(name, dottedPath string) (RuleTarget, error) {
	if _, err := harness.ParsePortableID(name); err != nil {
		return RuleTarget{}, ErrRuleName
	}
	segments, err := parseRuleSegments(dottedPath)
	if err != nil {
		return RuleTarget{}, err
	}
	segments = append(segments, name+".md")
	rel := harness.RelativePath(strings.Join(segments, "/"))
	if !harness.ValidateConceptEntry(rel) {
		return RuleTarget{}, ErrRuleName
	}
	return RuleTarget{RelativePath: rel}, nil
}

// SourcePath resolves the rule target once inside its manifest-owned container.
func (t RuleTarget) SourcePath(folder harness.Folder) harness.ResourcePath {
	return harness.ResolveResource(folder, t.RelativePath)
}

// RuleSelection is an optional container-relative directory subtree for sync.
type RuleSelection struct {
	Prefix harness.RelativePath
}

// ParseRuleSelection maps an optional dotted directory nesting to a selected subtree prefix.
func ParseRuleSelection(dottedPath string) (RuleSelection, error) {
	segments, err := parseRuleSegments(dottedPath)
	if err != nil {
		return RuleSelection{}, err
	}
	return RuleSelection{Prefix: harness.RelativePath(strings.Join(segments, "/"))}, nil
}

// Matches reports whether rel belongs to the selected subtree or the whole container.
func (s RuleSelection) Matches(rel harness.RelativePath) bool {
	if s.Prefix == "" {
		return true
	}
	return strings.HasPrefix(string(rel), string(s.Prefix)+"/")
}

func parseRuleSegments(dottedPath string) ([]string, error) {
	if dottedPath == "" {
		return nil, nil
	}
	parts := strings.Split(dottedPath, ".")
	segments := make([]string, 0, len(parts))
	for _, part := range parts {
		if _, err := harness.ParsePortableID(part); err != nil {
			return nil, ErrRulePath
		}
		segments = append(segments, part)
	}
	return segments, nil
}
