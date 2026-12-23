package skill_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	codecCommit           = "cccccccccccccccccccccccccccccccccccccccc"
	codecRepository       = "https://github.com/acme/skills&tools.git"
	codecEscapingRoot     = "/tmp/<root>&\u2028\u2029"
	codecReplacementByte  = "\xff"
	codecEmptyLockBytes   = "{\"schema_version\":1,\"entries\":[]}\n"
	codecEmptyReceiptJSON = "{\"schema_version\":1,\"root\":\"/tmp/harness\",\"entries\":[]}\n"
	codecGuidePath        = "docs/guide.md"
)

func TestCodecEncodingPreservesCanonicalBytesAndEscaping(t *testing.T) {
	f := newFixture(t)

	emptyLock, err := manifestadapter.EncodeLock(f.validator, skilldomain.Lock{
		SchemaVersion: skilldomain.LockSchemaVersion,
		Entries:       []skilldomain.LockEntry{},
	})
	require.NoError(t, err)
	assert.Equal(t, codecEmptyLockBytes, string(emptyLock))

	localEntry := skilldomain.LockEntry{
		Scope:             testSharedScope,
		ID:                testReviewID,
		DeclarationSHA256: testHashA,
		Source:            skilldomain.Source{Type: harness.SkillSourceLocal, Path: testReviewID},
		Destination:       "review",
		ContentSHA256:     testHashB,
	}
	localLock, err := manifestadapter.EncodeLock(f.validator, skilldomain.Lock{
		SchemaVersion: skilldomain.LockSchemaVersion,
		Entries:       []skilldomain.LockEntry{localEntry},
	})
	require.NoError(t, err)
	expectedLocalLock := fmt.Sprintf(`{"schema_version":1,"entries":[{"scope":"shared","id":"review","declaration_sha256":"%s","source":{"type":"local","path":"review"},"destination":"review","content_sha256":"%s"}]}`+"\n", testHashA, testHashB)
	assert.Equal(t, expectedLocalLock, string(localLock))

	gitEntry := skilldomain.LockEntry{
		Scope:             testSharedScope,
		ID:                testReviewID,
		DeclarationSHA256: testHashA,
		Source: skilldomain.Source{
			Type:           harness.SkillSourceGit,
			Repository:     codecRepository,
			SkillPath:      "skills/review",
			RequestedRef:   "refs/heads/main",
			ResolvedCommit: codecCommit,
		},
		Destination:   "review",
		ContentSHA256: testHashB,
	}
	gitLock, err := manifestadapter.EncodeLock(f.validator, skilldomain.Lock{
		SchemaVersion: skilldomain.LockSchemaVersion,
		Entries:       []skilldomain.LockEntry{gitEntry},
	})
	require.NoError(t, err)
	expectedGitLock := fmt.Sprintf(`{"schema_version":1,"entries":[{"scope":"shared","id":"review","declaration_sha256":"%s","source":{"type":"git","repository":"https://github.com/acme/skills\u0026tools.git","skill_path":"skills/review","requested_ref":"refs/heads/main","resolved_commit":"%s"},"destination":"review","content_sha256":"%s"}]}`+"\n", testHashA, codecCommit, testHashB)
	assert.Equal(t, expectedGitLock, string(gitLock))

	emptyReceipt, err := f.mutator.EncodeOwnership(skilldomain.Ownership{
		SchemaVersion: skilldomain.OwnershipSchemaVersion,
		Root:          "/tmp/harness",
		Entries:       []skilldomain.OwnershipEntry{},
	})
	require.NoError(t, err)
	assert.Equal(t, codecEmptyReceiptJSON, string(emptyReceipt))

	receipt := skilldomain.Ownership{
		SchemaVersion: skilldomain.OwnershipSchemaVersion,
		Root:          codecEscapingRoot + codecReplacementByte,
		Entries: []skilldomain.OwnershipEntry{{
			Scope:             testSharedScope,
			ID:                testReviewID,
			Target:            "skills/shared/review",
			DeclarationSHA256: testHashA,
			ContentSHA256:     testHashB,
			Files:             []string{codecGuidePath, fixtureSkillFileName},
		}},
	}
	encodedReceipt, err := f.mutator.EncodeOwnership(receipt)
	require.NoError(t, err)
	expectedReceipt := fmt.Sprintf(`{"schema_version":1,"root":"/tmp/\u003croot\u003e\u0026\u2028\u2029`+"\ufffd"+`","entries":[{"scope":"shared","id":"review","target":"skills/shared/review","declaration_sha256":"%s","content_sha256":"%s","files":["SKILL.md","docs/guide.md"]}]}`+"\n", testHashA, testHashB)
	assert.Equal(t, expectedReceipt, string(encodedReceipt))
}
