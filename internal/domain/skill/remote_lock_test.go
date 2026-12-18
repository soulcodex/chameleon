package skill_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
	skill "github.com/soulcodex/chameleon/internal/domain/skill"
)

func TestExtendRemoteLockAppendsSortedEntryAndPreservesPriorEntries(t *testing.T) {
	local := harness.SkillEntry{
		ID: "local", Scope: "shared", Enabled: true,
		Source: harness.SkillSource{Kind: harness.SkillSourceLocal, Path: "local"},
	}
	localScan := skill.EntryScan{Entry: local, PayloadSHA256: strings.Repeat("a", 64), DigestAvailable: true}
	base, findings := skill.ExtendLocalLock(skill.Lock{SchemaVersion: 1, Entries: []skill.LockEntry{}}, local, localScan)
	require.Empty(t, findings)
	remote := harness.SkillEntry{
		ID: "remote", Scope: "work", Enabled: true,
		Source: harness.SkillSource{
			Kind: harness.SkillSourceGit, Repository: testGitHubRepoURL,
			SkillPath: ".", Ref: "refs/heads/main",
		},
	}
	lock, findings := skill.ExtendRemoteLock(base, remote, strings.Repeat("b", 40), strings.Repeat("c", 64))
	require.Empty(t, findings)
	require.Len(t, lock.Entries, 2)
	assert.Equal(t, base.Entries[0], lock.Entries[0])
	assert.Equal(t, "work", string(lock.Entries[1].Scope))
	assert.Equal(t, harness.RepositoryPath("."), lock.Entries[1].Source.SkillPath)
	assert.Equal(t, strings.Repeat("b", 40), lock.Entries[1].Source.ResolvedCommit)

	_, findings = skill.ExtendRemoteLock(lock, remote, strings.Repeat("b", 40), strings.Repeat("c", 64))
	require.NotEmpty(t, findings)
	_, findings = skill.ExtendRemoteLock(skill.Lock{SchemaVersion: 2}, remote, strings.Repeat("b", 40), strings.Repeat("c", 64))
	require.NotEmpty(t, findings)
	pinned := remote
	pinned.ID = "pinned"
	pinned.Source.Ref = strings.Repeat("d", 40)
	_, findings = skill.ExtendRemoteLock(base, pinned, strings.Repeat("b", 40), strings.Repeat("c", 64))
	require.NotEmpty(t, findings)
}
