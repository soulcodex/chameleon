package skill_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
	skill "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	ownershipTestCodeInvalid     = "ownership.invalid"
	ownershipTestCodeDuplicate   = "ownership.duplicate_entry"
	ownershipTestCodeInvalidFile = "ownership.invalid_file_path"
	ownershipTestPath            = "skills-owned.json"
	ownershipTestRoot            = "/tmp/harness"
	ownershipTestScope           = "shared"
	ownershipTestID              = "review"
	ownershipTestTarget          = "skills/shared/review"
	ownershipTestSkillFile       = "SKILL.md"
)

func ownershipTestEntry(scope, id, target string, files ...string) skill.OwnershipEntry {
	return skill.OwnershipEntry{
		Scope:             harness.PortableID(scope),
		ID:                harness.PortableID(id),
		Target:            harness.ResourcePath(target),
		DeclarationSHA256: strings.Repeat("a", 64),
		ContentSHA256:     strings.Repeat("b", 64),
		Files:             files,
	}
}

func TestValidateOwnershipRejectsDuplicateIdentitiesAndTargets(t *testing.T) {
	first := ownershipTestEntry(ownershipTestScope, ownershipTestID, ownershipTestTarget, ownershipTestSkillFile)
	testCases := []struct {
		name    string
		entries []skill.OwnershipEntry
		want    string
	}{
		{
			name: "duplicate scoped identity",
			entries: []skill.OwnershipEntry{
				first,
				ownershipTestEntry(ownershipTestScope, ownershipTestID, "skills/shared/other", ownershipTestSkillFile),
			},
			want: ownershipTestCodeDuplicate,
		},
		{
			name: "duplicate target distinct identity",
			entries: []skill.OwnershipEntry{
				first,
				ownershipTestEntry(ownershipTestScope, "other", ownershipTestTarget, ownershipTestSkillFile),
			},
			want: ownershipTestCodeDuplicate,
		},
		{
			name: "case colliding target",
			entries: []skill.OwnershipEntry{
				first,
				ownershipTestEntry(ownershipTestScope, "other", "SKILLS/shared/review", ownershipTestSkillFile),
			},
			want: ownershipTestCodeDuplicate,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			receipt := skill.Ownership{SchemaVersion: skill.OwnershipSchemaVersion, Root: ownershipTestRoot, Entries: testCase.entries}
			findings := skill.ValidateOwnership(receipt, ownershipTestPath)
			require.Len(t, findings, 1)
			assert.Equal(t, testCase.want, findings[0].Code)
		})
	}
}

func TestValidateOwnershipRejectsUnsafeEmptyAndCaseCollidingFiles(t *testing.T) {
	testCases := []struct {
		name  string
		files []string
	}{
		{name: "empty files", files: nil},
		{name: "unsafe file", files: []string{"../escape.md"}},
		{name: "case colliding files", files: []string{"docs/Guide.md", "docs/guide.md"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			receipt := skill.Ownership{
				SchemaVersion: skill.OwnershipSchemaVersion,
				Root:          ownershipTestRoot,
				Entries:       []skill.OwnershipEntry{ownershipTestEntry(ownershipTestScope, ownershipTestID, ownershipTestTarget, testCase.files...)},
			}
			findings := skill.ValidateOwnership(receipt, ownershipTestPath)
			require.Len(t, findings, 1)
			assert.Equal(t, ownershipTestCodeInvalidFile, findings[0].Code)
		})
	}
}

func TestValidateOwnershipRejectsInvalidVersionAndRoot(t *testing.T) {
	testCases := []skill.Ownership{
		{SchemaVersion: 2, Root: ownershipTestRoot, Entries: []skill.OwnershipEntry{}},
		{SchemaVersion: skill.OwnershipSchemaVersion, Entries: []skill.OwnershipEntry{}},
	}
	for _, receipt := range testCases {
		findings := skill.ValidateOwnership(receipt, ownershipTestPath)
		require.Len(t, findings, 1)
		assert.Equal(t, ownershipTestCodeInvalid, findings[0].Code)
	}
}
