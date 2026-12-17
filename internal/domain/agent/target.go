package agent

import (
	"errors"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// ErrAgentID reports an unsafe or reserved canonical agent identifier.
var ErrAgentID = errors.New("agent id must be a lower-case portable identifier without extension or reserved control name")

// AddTarget is one canonical agent id and its derived container-relative source path.
type AddTarget struct {
	ID           harness.PortableID
	RelativePath harness.RelativePath
}

// ParseID validates a canonical literal frontmatter agent identifier without normalization.
func ParseID(raw string) (harness.PortableID, error) {
	id, err := harness.ParsePortableID(raw)
	if err != nil {
		return "", ErrAgentID
	}
	return id, nil
}

// ParseAddTarget maps a canonical agent id to its derived Markdown source path.
func ParseAddTarget(raw string) (AddTarget, error) {
	id, err := ParseID(raw)
	if err != nil {
		return AddTarget{}, err
	}
	rel := harness.RelativePath(string(id) + ".md")
	if !harness.ValidateConceptEntry(rel) {
		return AddTarget{}, ErrAgentID
	}
	return AddTarget{ID: id, RelativePath: rel}, nil
}

// SourcePath resolves the add target once inside its manifest-owned container.
func (t AddTarget) SourcePath(folder harness.Folder) harness.ResourcePath {
	return harness.ResolveResource(folder, t.RelativePath)
}
