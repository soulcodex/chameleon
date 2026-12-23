package skill_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	testPayloadSkillContent = "---\nname: alpha\ndescription: deterministic\n---\nbody\n"
	testVectorADigest       = "061db2828370c64b24ab75c4abee172019472993ae7de33a5d3c29511e4cc368"
	testVectorBDigest       = "ff3ba66b66b7ad7a80b104837e9b9efb0357a4700842b8c66520924be9e53ed8"
	testVectorContentDigest = "b93df86d5c783478c3610bdcc53c2871fca4274d3d9cc25186f1252e4ca11c88"
	testVectorPathDigest    = "157909bb10083c481bb391cf93a4746d013c3af83bdd461cb7fa689e5a960216"
	testVectorExecDigest    = "089a505789f8b6a4fe19ab50f9f21cd7c35b3e6dbc0223adb6ebdb0687e5d346"

	testLocalDeclDigest       = "a762ee5430fa503a4671af3ceec090381ec6ea4f3c8a05a07a948894c1050053"
	testExplicitDestDigest    = "6eb0ee95d61f88affc8e6816144472e3574f98424709660ba80ffde466121c15"
	testGitNoRefDigest        = "a5d8ae13d5a9837e08b1fc689ad644e6c21fa2a6732c81e565707f6267d77eab"
	testGitRefDigest          = "e8295ef27a0cfe4e25d730efa9daacc5df9dd019b31a502d5828a8add316ef44"
	testGitCommitDigest       = "fd0987cb238e307da368bc665dd3621d4209c25a7b5c8230a92d9ff99280c5b6"
	testRepository            = "https://example.invalid/team/skills.git"
	testSkillPath             = "skills/remote-review"
	testRemoteRef             = "refs/heads/main"
	testCommit                = "0123456789abcdef0123456789abcdef01234567"
	testPayloadScriptContent  = "#!/bin/sh\necho safe\n"
	testPayloadRefContent     = "# ref\n"
	testPayloadHiddenContent  = "\x00\xff\x10"
	testPayloadChangedContent = "# changed\n"
	testPayloadOtherPath      = "docs/other.md"
	testPayloadLocalReviewID  = "local-review"
	testPayloadRemoteReviewID = "remote-review"
	testPayloadShared         = "shared"
	testPayloadWork           = "work"
	testPayloadTokenEnv       = "OPTIONAL_SKILLS_TOKEN"
	testPayloadRefPath        = "docs/ref.md"
	testPayloadScriptPath     = "scripts/tool.sh"
	testPayloadHiddenPath     = ".hidden.bin"
)

func TestPayloadSHA256IndependentVectors(t *testing.T) {
	vectorA := []skill.PayloadFile{{
		Path:    "SKILL.md",
		Content: []byte(testPayloadSkillContent),
	}}
	digest, err := skill.PayloadSHA256(vectorA)
	require.NoError(t, err)
	assert.Equal(t, testVectorADigest, digest)

	vectorB := []skill.PayloadFile{
		{Path: testPayloadRefPath, Content: []byte(testPayloadRefContent)},
		{Path: testPayloadScriptPath, Content: []byte(testPayloadScriptContent), Executable: true},
		{Path: testPayloadHiddenPath, Content: []byte(testPayloadHiddenContent)},
	}
	digest, err = skill.PayloadSHA256(vectorB)
	require.NoError(t, err)
	assert.Equal(t, testVectorBDigest, digest)

	reversed := []skill.PayloadFile{vectorB[2], vectorB[1], vectorB[0]}
	ordered, err := skill.PayloadSHA256(reversed)
	require.NoError(t, err)
	assert.Equal(t, testVectorBDigest, ordered, "enumeration order changed payload digest")

	changedContent := []skill.PayloadFile{
		{Path: testPayloadRefPath, Content: []byte(testPayloadChangedContent)},
		{Path: testPayloadScriptPath, Content: []byte(testPayloadScriptContent), Executable: true},
		{Path: testPayloadHiddenPath, Content: []byte(testPayloadHiddenContent)},
	}
	digest, err = skill.PayloadSHA256(changedContent)
	require.NoError(t, err)
	assert.Equal(t, testVectorContentDigest, digest)

	changedPath := []skill.PayloadFile{
		{Path: testPayloadOtherPath, Content: []byte(testPayloadRefContent)},
		{Path: testPayloadScriptPath, Content: []byte(testPayloadScriptContent), Executable: true},
		{Path: testPayloadHiddenPath, Content: []byte(testPayloadHiddenContent)},
	}
	digest, err = skill.PayloadSHA256(changedPath)
	require.NoError(t, err)
	assert.Equal(t, testVectorPathDigest, digest)

	changedExecutable := []skill.PayloadFile{
		{Path: testPayloadRefPath, Content: []byte(testPayloadRefContent)},
		{Path: testPayloadScriptPath, Content: []byte(testPayloadScriptContent), Executable: false},
		{Path: testPayloadHiddenPath, Content: []byte(testPayloadHiddenContent)},
	}
	digest, err = skill.PayloadSHA256(changedExecutable)
	require.NoError(t, err)
	assert.Equal(t, testVectorExecDigest, digest)

	_, err = skill.PayloadSHA256([]skill.PayloadFile{
		{Path: testPayloadRefPath, Content: []byte(testPayloadRefContent)},
		{Path: testPayloadRefPath, Content: []byte(testPayloadChangedContent)},
	})
	assert.ErrorIs(t, err, skill.ErrDuplicatePayloadPath)

	_, err = skill.PayloadSHA256([]skill.PayloadFile{{Path: "../escape", Content: []byte("x")}})
	assert.ErrorIs(t, err, skill.ErrUnsafePayloadPath)
}

func TestDeclarationSHA256IndependentVectors(t *testing.T) {
	local := harness.SkillEntry{
		ID:      testPayloadLocalReviewID,
		Scope:   testPayloadShared,
		Enabled: true,
		Source:  harness.SkillSource{Kind: harness.SkillSourceLocal, Path: testPayloadLocalReviewID},
	}
	digest, err := skill.DeclarationSHA256(local)
	require.NoError(t, err)
	assert.Equal(t, testLocalDeclDigest, digest)

	disabled := local
	disabled.Enabled = false
	disabledDigest, err := skill.DeclarationSHA256(disabled)
	require.NoError(t, err)
	assert.Equal(t, testLocalDeclDigest, disabledDigest, "enabled must not affect declaration identity")

	explicitDestination := harness.RelativePath("installed/review")
	withDestination := local
	withDestination.Destination = &explicitDestination
	digest, err = skill.DeclarationSHA256(withDestination)
	require.NoError(t, err)
	assert.Equal(t, testExplicitDestDigest, digest)

	gitNoRef := harness.SkillEntry{
		ID:      testPayloadRemoteReviewID,
		Scope:   testPayloadWork,
		Enabled: true,
		Source: harness.SkillSource{
			Kind:       harness.SkillSourceGit,
			Repository: testRepository,
			SkillPath:  testSkillPath,
		},
	}
	digest, err = skill.DeclarationSHA256(gitNoRef)
	require.NoError(t, err)
	assert.Equal(t, testGitNoRefDigest, digest, "absent requested_ref must be omitted")

	withToken := gitNoRef
	withToken.Source.TokenEnv = testPayloadTokenEnv
	digest, err = skill.DeclarationSHA256(withToken)
	require.NoError(t, err)
	assert.Equal(t, testGitNoRefDigest, digest, "token_env must not affect declaration identity")

	gitWithRef := gitNoRef
	gitWithRef.Source.Ref = testRemoteRef
	digest, err = skill.DeclarationSHA256(gitWithRef)
	require.NoError(t, err)
	assert.Equal(t, testGitRefDigest, digest)

	gitWithCommit := gitNoRef
	gitWithCommit.Source.Ref = testCommit
	digest, err = skill.DeclarationSHA256(gitWithCommit)
	require.NoError(t, err)
	assert.Equal(t, testGitCommitDigest, digest)
}
