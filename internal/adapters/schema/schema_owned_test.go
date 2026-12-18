package schema_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	keyPathField   = "path"
	keyContentSHA  = "content_sha256"
	keySkillPath   = "skill_path"
	valueGit       = "git"
	valueRemote    = "remote"
	schemaRootPath = "/tmp/harness"
)

const (
	keyRepositoryField = "repository"
	keyRootField       = "root"
)

func TestSchemasAllowRemoteRootPathAndValidateOwnedReceipt(t *testing.T) {
	validator := newTestValidator(t)
	remoteEntry := map[string]any{
		keyID: valueRemote, keyScope: sharedScope, "enabled": true,
		keySource: map[string]any{
			keySourceType: valueGit, keyRepositoryField: "https://github.com/team/skills.git",
			keySkillPath: ".", "ref": "refs/heads/main",
		},
	}
	manifest := map[string]any{
		keyAPIVersion: testAPI,
		"locations": map[string]any{
			"skills": map[string]any{
				"scopes":   map[string]any{sharedScope: map[string]any{keyPathField: sharedScope}},
				keyEntries: []any{remoteEntry},
			},
		},
	}
	issues, err := validator.ValidateManifest(manifest)
	require.NoError(t, err)
	assert.Empty(t, issues)
	local := map[string]any{
		keyID: valueLocal, keyScope: sharedScope,
		keySource: map[string]any{keySourceType: valueLocal, keyPathField: "."},
	}
	issues, err = validator.ValidateManifest(map[string]any{
		keyAPIVersion: testAPI,
		"locations": map[string]any{
			"skills": map[string]any{
				"scopes":   map[string]any{sharedScope: map[string]any{keyPathField: sharedScope}},
				keyEntries: []any{local},
			},
		},
	})
	require.NoError(t, err)
	assert.NotEmpty(t, issues, "local path dot must remain strict")
	lock := map[string]any{
		keySchemaVersion: json.Number("1"),
		keyEntries: []any{map[string]any{
			keyScope: sharedScope, keyID: valueRemote, keyDeclaration: strings.Repeat("a", 64),
			keySource: map[string]any{
				keySourceType: valueGit, keyRepositoryField: "https://github.com/team/skills.git",
				keySkillPath: ".", "resolved_commit": strings.Repeat("c", 40),
			},
			keyDestination: valueRemote, keyContentSHA: strings.Repeat("b", 64),
		}},
	}
	issues, err = validator.ValidateLock(lock)
	require.NoError(t, err)
	assert.Empty(t, issues)

	owned := map[string]any{
		keySchemaVersion: json.Number("1"), keyRootField: schemaRootPath,
		keyEntries: []any{map[string]any{
			keyScope: sharedScope, keyID: valueRemote, "target": "skills/shared/remote",
			keyDeclaration: strings.Repeat("a", 64), keyContentSHA: strings.Repeat("b", 64),
			"files": []any{"SKILL.md", "docs/guide.md"},
		}},
	}
	issues, err = validator.ValidateOwnership(owned)
	require.NoError(t, err)
	assert.Empty(t, issues)
	for _, invalid := range []map[string]any{
		{keySchemaVersion: json.Number("2"), keyRootField: schemaRootPath, keyEntries: []any{}},
		{keySchemaVersion: json.Number("1"), keyRootField: "", keyEntries: []any{}},
		{keySchemaVersion: json.Number("1"), keyRootField: schemaRootPath, keyEntries: []any{}, "extra": true},
		{keySchemaVersion: json.Number("1"), keyRootField: schemaRootPath, keyEntries: []any{map[string]any{
			keyScope: sharedScope, keyID: valueRemote, "target": "skills/shared/remote",
			keyDeclaration: strings.Repeat("a", 64), keyContentSHA: strings.Repeat("b", 64),
			"files": []any{},
		}}},
	} {
		issues, err = validator.ValidateOwnership(invalid)
		require.NoError(t, err)
		assert.NotEmpty(t, issues)
	}
}
