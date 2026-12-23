package skill_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
	skill "github.com/soulcodex/chameleon/internal/domain/skill"
)

const testGitHubRepoURL = "https://github.com/team/repo.git"

func TestParseRepositoryCanonicalizesGitHubSources(t *testing.T) {
	for _, raw := range []string{
		"team/repo",
		"team/repo.git",
		"https://github.com/team/repo",
		testGitHubRepoURL,
	} {
		repository, err := skill.ParseRepository(raw)
		require.NoError(t, err, "source %q", raw)
		assert.Equal(t, "team", repository.Owner)
		assert.Equal(t, "repo", repository.Name)
		assert.Equal(t, testGitHubRepoURL, repository.Canonical)
	}
	_, err := skill.ParseRepository("https://gitlab.com/team/repo.git")
	assert.ErrorIs(t, err, skill.ErrUnsupportedRepository)
	for _, raw := range []string{
		"", "team", "team/repo/extra",
		"http://github.com/team/repo",
		"https://user:pass@github.com/team/repo",
		"https://github.com:443/team/repo",
		"https://github.com/team/repo?ref=main",
		"https://github.com/team/repo#fragment",
		"team/..", ".github/repo",
		"team/repo\n",
	} {
		_, err := skill.ParseRepository(raw)
		assert.ErrorIs(t, err, skill.ErrInvalidRepository, "source %q", raw)
	}
}

func TestValidRefSelectorAndRepositoryPath(t *testing.T) {
	for _, ref := range []string{"main", "refs/heads/main", "refs/tags/v1.0", "feature/topic", "0123456789abcdef0123456789abcdef01234567"} {
		assert.True(t, skill.ValidRefSelector(ref), "ref %q", ref)
	}
	for _, ref := range []string{"", "-bad", "refs/other/main", "refs/heads/", "a/../b", "bad ref", "a//b"} {
		assert.False(t, skill.ValidRefSelector(ref), "ref %q", ref)
	}
	assert.True(t, harness.ValidRepositoryPath("."))
	assert.True(t, harness.ValidRepositoryPath("skills/remote-review"))
	assert.False(t, harness.ValidRepositoryPath(""))
	assert.False(t, harness.ValidRepositoryPath("./skills"))
	assert.False(t, harness.ValidRepositoryPath("../escape"))
	assert.False(t, harness.ValidRepositoryPath("skills//review"))
	assert.False(t, harness.ValidRelativePath("."))
}
