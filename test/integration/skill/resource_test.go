package skill_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"
)

const (
	reviewSkillMD = "---\nname: Review Portable Name\ndescription: Review fixture\nx-custom: keep-exact\n---\n# Review body\n"
	processMarker = "PROCESS_LAUNCHED_SENTINEL"
	scriptModeDoc = "#!/bin/sh\nprintf launched > "
	payloadSecret = "PAYLOAD_SECRET_MARKER"
)

func prepareResourceFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	scopes, profiles := defaultScopesProfiles()
	writeBaseManifest(f, scopes, profiles, emptyEntriesBlock())
	f.chmod(testManifestFile, testManifestMode)
	f.write(testLockFile, emptyLockJSON())
	return f
}

func TestDeclarePreservesFullPayloadAndDetectsHiddenOrExecutableDrift(t *testing.T) {
	f := prepareResourceFixture(t)
	root := "skills/shared/review/"
	f.write(root+fixtureSkillFileName, reviewSkillMD)
	f.write(root+"docs/guide.md", "# Guide\n")
	f.write(root+"docs/notes 1.txt", "space resource\n")
	f.write("skills/shared/shared-note.txt", "shared scope note\n")
	f.symlink("../../shared-note.txt", root+testImportLinkPath)
	f.writeBytes(root+".secret.bin", []byte{0, 1, 255, 10}, testSecretMode)
	f.writeMode(root+".private/info.txt", "hidden nested\n", testSecretMode)
	markerPath := filepath.Join(f.base, processMarker)
	f.writeMode(root+testImportScriptPath, scriptModeDoc+markerPath+"\nexit 99\n", testExecMode)
	before := f.tree()

	report, err := f.declare(testReviewID, testSharedScope, testReviewID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare full payload report=%#v", report)
	require.Len(t, report.Committed, 2)
	for path, entry := range before {
		if path == testManifestFile || path == testLockFile {
			continue
		}
		assert.Equal(t, entry, f.tree()[path], "declare changed payload entry %s", path)
	}
	_, err = os.Lstat(markerPath)
	assert.True(t, errors.Is(err, os.ErrNotExist), "declare executed payload script: %v", err)
	assert.Equal(t, reviewSkillMD, f.read(root+fixtureSkillFileName), "unknown metadata or body bytes changed")
	lockBefore := f.read(testLockFile)
	checkReport := f.check()
	assert.False(t, checkReport.HasErrors(), "initial full payload check errors = %#v", checkReport.Errors)

	f.remove(root + ".secret.bin")
	beforeHiddenCheck := f.tree()
	checkReport = f.check()
	require.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift), "hidden resource removal not detected: %#v", checkReport.Errors)
	assert.Equal(t, beforeHiddenCheck, f.tree(), "check after hidden removal changed tree")
	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "relock after hidden removal report=%#v", report)
	assert.NotEqual(t, lockBefore, f.read(testLockFile))
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "check after hidden relock errors = %#v", checkReport.Errors)

	lockBefore = f.read(testLockFile)
	f.chmod(root+"docs/guide.md", testSecretMode)
	assert.False(t, f.check().HasErrors(), "non-executable permission bit changed integrity")
	report, err = f.lock(false)
	require.NoError(t, err)
	assert.Empty(t, report.Committed, "non-executable permission change rewrote lock")
	assert.Equal(t, lockBefore, f.read(testLockFile))

	f.chmod(root+testImportScriptPath, 0o700)
	assert.False(t, f.check().HasErrors(), "executable bit subset changed integrity")
	report, err = f.lock(false)
	require.NoError(t, err)
	assert.Empty(t, report.Committed, "equivalent executable mode rewrote lock")

	f.chmod(root+testImportScriptPath, testFileMode)
	checkReport = f.check()
	require.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift), "executable bit change not detected")
	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "relock executable change report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.NotEqual(t, lockBefore, f.read(testLockFile))
	assert.False(t, f.check().HasErrors())
	_, err = os.Lstat(markerPath)
	assert.True(t, errors.Is(err, os.ErrNotExist), "payload script executed during relock: %v", err)
}

func TestDeclareRejectsInvalidMetadataAndUnsafeResourcesWithoutWrites(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(t *testing.T, f *fixture, tree string)
		wantCode string
	}{
		{
			name: "missing description",
			setup: func(_ *testing.T, f *fixture, tree string) {
				f.write(tree+"/SKILL.md", "---\nname: bad\n---\n# body\n")
			},
			wantCode: testCodeMetadataDescription,
		},
		{
			name: "non-string name",
			setup: func(_ *testing.T, f *fixture, tree string) {
				f.write(tree+"/SKILL.md", "---\nname: [not-string]\ndescription: valid\n---\n# body\n")
			},
			wantCode: "skill.metadata_name",
		},
		{
			name: "missing skill file",
			setup: func(_ *testing.T, f *fixture, tree string) {
				f.write(tree+"/data.txt", "no metadata\n")
			},
			wantCode: "skill.metadata_missing",
		},
		{
			name: "escaping link",
			setup: func(_ *testing.T, f *fixture, tree string) {
				f.write(tree+"/SKILL.md", reviewSkillMD)
				f.write("outside.txt", payloadSecret)
				f.symlink("../../../outside.txt", tree+"/leak.txt")
			},
			wantCode: "path.escape",
		},
		{
			name: "directory link",
			setup: func(_ *testing.T, f *fixture, tree string) {
				f.write(tree+"/SKILL.md", reviewSkillMD)
				f.write(tree+"/real/info.txt", "nested\n")
				f.symlink("real", tree+"/alias")
			},
			wantCode: "skill.resource_directory_link",
		},
		{
			name: "special file",
			setup: func(t *testing.T, f *fixture, tree string) {
				f.write(tree+"/SKILL.md", reviewSkillMD)
				path := filepath.Join(f.root, filepath.FromSlash(tree), "pipe")
				require.NoError(t, os.MkdirAll(filepath.Dir(path), testSkillDirMode))
				require.NoError(t, unix.Mkfifo(path, testFileMode))
			},
			wantCode: testCodeResourceSpecial,
		},
		{
			name: "unsafe resource name",
			setup: func(_ *testing.T, f *fixture, tree string) {
				f.write(tree+"/SKILL.md", reviewSkillMD)
				f.write(tree+"/bad\\name.txt", "unsafe\n")
			},
			wantCode: "skill.resource_path",
		},
		{
			name: "over-budget hidden markdown",
			setup: func(_ *testing.T, f *fixture, tree string) {
				f.write(tree+"/SKILL.md", reviewSkillMD)
				f.write(tree+"/.private/over.md", strings.Repeat(testOverLimitLine, 301))
			},
			wantCode: testCodeMarkdownOverLimit,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := prepareResourceFixture(t)
			tree := "skills/shared/candidate"
			testCase.setup(t, f, tree)
			before := f.tree()
			report, err := f.declare("candidate", testSharedScope, "candidate", "", false)
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "declare accepted unsafe tree")
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode),
				"conflicts = %#v, want code %s", report.Conflicts, testCase.wantCode)
			assert.Equal(t, before, f.tree(), "rejected declare changed tree")
			assert.NotContains(t, f.read(testManifestFile), "id: candidate")
			for _, finding := range report.Conflicts {
				assert.NotContains(t, strings.Join([]string{finding.Message, finding.Fix}, " "), payloadSecret)
			}
		})
	}
}
