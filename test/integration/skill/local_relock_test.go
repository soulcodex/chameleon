package skill_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func prepareDeclaredLocalSkill(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	scopes, profiles := defaultScopesProfiles()
	writeBaseManifest(f, scopes, profiles, emptyEntriesBlock())
	f.chmod(testManifestFile, testManifestMode)
	f.write(testReviewMainPath, validSkillContent(testReviewID, "Review fixture", "# Review body"))
	f.write("skills/shared/review/"+skillTreeResourcePath, "original resource\n")
	return f
}

func TestDeclarePlansManifestThenLockAndLocalRelockBlessesEdits(t *testing.T) {
	f := prepareDeclaredLocalSkill(t)
	payloadBefore := map[string]string{
		testReviewMainPath: f.read(testReviewMainPath),
		"skills/shared/review/" + skillTreeResourcePath: f.read("skills/shared/review/" + skillTreeResourcePath),
	}
	beforeDry := f.tree()
	report, err := f.declare(testReviewID, testSharedScope, testReviewID, "installed/review", true)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "dry-run declare report=%#v", report)
	require.Len(t, report.Proposed, 2)
	assert.Equal(t, testManifestFile, report.Proposed[0].Path)
	assert.Equal(t, testLockFile, report.Proposed[1].Path)
	assert.Equal(t, beforeDry, f.tree(), "dry-run declare changed tree")

	report, err = f.declare(testReviewID, testSharedScope, testReviewID, "installed/review", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare report=%#v", report)
	require.Len(t, report.Committed, 2)
	assert.Equal(t, testManifestFile, report.Committed[0].Path)
	assert.Equal(t, testLockFile, report.Committed[1].Path)
	manifest := f.read(testManifestFile)
	for _, want := range []string{"id: review", testScopeSharedYAML, "destination: installed/review", "type: local", "path: review"} {
		assert.Contains(t, manifest, want)
	}
	lock := f.read(testLockFile)
	for _, want := range []string{`"scope":"shared","id":"review"`, `"path":"review"`, `"destination":"installed/review"`} {
		assert.Contains(t, lock, want)
	}
	assert.Contains(t, lock, "\n")
	for path, content := range payloadBefore {
		assert.Equal(t, content, f.read(path), "declare rewrote payload %s", path)
	}
	checkReport := f.check()
	assert.False(t, checkReport.HasErrors(), "check errors = %#v", checkReport.Errors)
	assert.Empty(t, checkReport.Warnings)

	f.write("skills/shared/review/"+skillTreeResourcePath, "intended local edit\n")
	beforeCheck := f.tree()
	checkReport = f.check()
	require.True(t, checkReport.HasErrors(), "edited local bytes were not diagnosed")
	assert.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift))
	assert.Equal(t, beforeCheck, f.tree(), "offline check changed tree")
	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "local relock report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.Equal(t, testLockFile, report.Committed[0].Path)
	assert.NotEqual(t, lock, f.read(testLockFile), "local relock did not update editable lock")
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "check after relock errors = %#v", checkReport.Errors)

	f.write("skills/shared/review-v2/SKILL.md", validSkillContent(testReviewID, "Review fixture v2", "# Review v2"))
	f.write("skills/shared/review-v2/data.txt", "v2 payload\n")
	edited := strings.Replace(f.read(testManifestFile), "        path: review\n", "        path: review-v2\n", 1)
	require.NotEqual(t, edited, f.read(testManifestFile))
	f.writeMode(testManifestFile, edited, testManifestMode)
	beforeIntentCheck := f.tree()
	checkReport = f.check()
	require.True(t, checkReport.HasErrors())
	assert.True(t, hasFindingCode(checkReport.Errors, testCodeDeclMismatch))
	assert.Equal(t, beforeIntentCheck, f.tree(), "source intent check changed tree")
	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "source intent relock report=%#v", report)
	assert.Contains(t, f.read(testLockFile), `"path":"review-v2"`)
	assert.Equal(t, "intended local edit\n", f.read("skills/shared/review/"+skillTreeResourcePath), "relock relocated or changed original tree")
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "check after source intent relock errors = %#v", checkReport.Errors)
}
