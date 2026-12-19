package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	queryPayloadMarker       = "QUERY_PAYLOAD_SECRET_MARKER"
	queryCurrentID           = "current"
	queryDriftedID           = "drifted"
	queryMissingID           = "missing"
	queryStaleID             = "stale"
	queryUnlockedID          = "unlocked"
	queryOmegaID             = "omega"
	queryExtraScope          = "extra"
	queryCodeResourceMissing = "resource.missing"
	queryCodeScopeMissing    = "skill.scope_missing"
	queryCodeInvalidLock     = "lock.invalid_json"
	queryInvalidLockBytes    = "{\"schema_version\":1,\"entries\":["
	queryCurrentHarnessPath  = "skills/shared/current"
	queryStatusFormat        = "%s/%s query condition=%s want=%s"
)

func TestSkillQueryClassifiesOutcomesInspectsSafelyAndNeverWrites(t *testing.T) {
	f := newFixture(t)
	scopes := "      " + testSharedScope + ": {path: shared}\n" +
		"      " + queryExtraScope + ": {path: extra}\n"
	profiles := "      default: {scopes: [shared]}\n"
	entries := "    entries:\n" +
		"      - id: stale\n" +
		"        scope: shared\n" +
		"        source: {type: local, path: stale}\n" +
		"      - id: current\n" +
		"        scope: shared\n" +
		"        source: {type: local, path: current}\n" +
		"      - id: unlocked\n" +
		"        scope: shared\n" +
		"        source: {type: local, path: unlocked}\n" +
		"      - id: missing\n" +
		"        scope: shared\n" +
		"        enabled: false\n" +
		"        source: {type: local, path: missing}\n" +
		"      - id: omega\n" +
		"        scope: extra\n" +
		"        source: {type: local, path: omega}\n" +
		"      - id: drifted\n" +
		"        scope: shared\n" +
		"        enabled: false\n" +
		"        source: {type: local, path: drifted}\n"
	writeBaseManifest(f, scopes, profiles, entries)
	currentFiles := []skilldomain.PayloadFile{
		{Path: fixtureSkillFileName, Content: []byte(validSkillContent(queryCurrentID, "Current fixture", "# Current\n"+queryPayloadMarker))},
		{Path: "bin/run.sh", Content: []byte("#!/bin/sh\necho safe\n"), Executable: true},
		{Path: ".meta/raw.bin", Content: []byte{0, 1, 255, 10}},
	}
	simpleFiles := []skilldomain.PayloadFile{
		{Path: fixtureSkillFileName, Content: []byte(validSkillContent(queryMissingID, "Fixture", "# Body\n"))},
	}
	driftedFiles := []skilldomain.PayloadFile{
		{Path: fixtureSkillFileName, Content: []byte(validSkillContent(queryDriftedID, "Drifted fixture", "# Drifted\n"))},
		{Path: filepath.Join("docs", "guide.md"), Content: []byte("# Guide\n")},
	}
	staleFiles := []skilldomain.PayloadFile{
		{Path: fixtureSkillFileName, Content: []byte(validSkillContent(queryStaleID, "Stale fixture", "# Stale\n"))},
	}
	omegaFiles := []skilldomain.PayloadFile{
		{Path: fixtureSkillFileName, Content: []byte(validSkillContent(queryOmegaID, "Omega fixture", "# Omega\n"))},
	}
	writeQueryFiles(f, "skills/shared/current", currentFiles)
	writeQueryFiles(f, "skills/shared/missing", simpleFiles)
	writeQueryFiles(f, "skills/shared/drifted", driftedFiles)
	writeQueryFiles(f, "skills/shared/stale", staleFiles)
	writeQueryFiles(f, "skills/extra/omega", omegaFiles)
	writeQueryFiles(f, "skills/shared/unlocked", []skilldomain.PayloadFile{
		{Path: fixtureSkillFileName, Content: []byte(validSkillContent(queryUnlockedID, "Unlocked fixture", "# Unlocked\n"))},
	})
	lockEntries := []skilldomain.LockEntry{
		queryLocalLockEntry(t, testSharedScope, queryCurrentID, queryCurrentID, currentFiles),
		queryLocalLockEntry(t, queryExtraScope, queryOmegaID, queryOmegaID, omegaFiles),
		queryLocalLockEntry(t, testSharedScope, queryDriftedID, queryDriftedID, driftedFiles),
		queryLocalLockEntry(t, testSharedScope, queryMissingID, queryMissingID, simpleFiles),
		queryLocalLockEntry(t, testSharedScope, queryStaleID, "older-path", staleFiles),
	}
	lockBytes, err := manifestadapter.EncodeLock(f.validator, skilldomain.SortLock(skilldomain.Lock{
		SchemaVersion: skilldomain.LockSchemaVersion, Entries: lockEntries,
	}))
	require.NoError(t, err)
	f.write(testLockFile, string(lockBytes))
	require.NoError(t, os.RemoveAll(filepath.Join(f.root, "skills", "shared", "missing")))
	f.write("skills/shared/drifted/docs/guide.md", "drifted\n")
	before := f.tree()

	list, err := f.listEntries("")
	require.NoError(t, err)
	keys := make([]string, 0, len(list.Entries))
	for _, entry := range list.Entries {
		keys = append(keys, string(entry.Scope)+"/"+string(entry.ID))
	}
	assert.Equal(t, []string{
		"extra/omega", "shared/current", "shared/drifted", "shared/missing",
		"shared/stale", "shared/unlocked",
	}, keys)
	summary := map[string]skillapp.EntrySummary{}
	for _, entry := range list.Entries {
		summary[string(entry.Scope)+"/"+string(entry.ID)] = entry
		assert.True(t, entry.LockPresent)
		assert.True(t, entry.LockValid)
	}
	for _, want := range []struct {
		key       string
		condition skilldomain.EntryCondition
		drift     bool
	}{
		{"extra/omega", skilldomain.EntryCurrent, false},
		{"shared/current", skilldomain.EntryCurrent, false},
		{"shared/drifted", skilldomain.EntryDrifted, true},
		{"shared/missing", skilldomain.EntryMissing, false},
		{"shared/stale", skilldomain.EntryStale, false},
		{"shared/unlocked", skilldomain.EntryUnlocked, false},
	} {
		entry := summary[want.key]
		assert.Equal(t, want.condition, entry.Condition, queryStatusFormat, entry.Scope, entry.ID, entry.Condition, want.condition)
		assert.Equal(t, want.drift, entry.Drift)
	}
	assert.False(t, summary["shared/drifted"].Enabled)
	assert.False(t, summary["shared/missing"].Enabled)
	assert.True(t, summary["shared/unlocked"].Enabled)
	assert.Equal(t, harness.ResourcePath(queryCurrentHarnessPath), summary["shared/current"].Path)
	assert.Equal(t, harness.RelativePath(queryCurrentID), summary["shared/current"].Destination)
	assert.False(t, summary["shared/unlocked"].HasLockEntry)
	require.Len(t, list.Findings, 4)
	wantFindings := []struct {
		code string
		path string
	}{
		{testCodeDeclMismatch, testLockFile},
		{testCodeEntryMissing, testLockFile},
		{testCodeContentDrift, "skills/shared/drifted"},
		{queryCodeResourceMissing, "skills/shared/missing"},
	}
	for index, want := range wantFindings {
		assert.Equal(t, want.code, list.Findings[index].Code, "finding %d=%#v", index, list.Findings[index])
		assert.Equal(t, want.path, list.Findings[index].Path, "finding %d=%#v", index, list.Findings[index])
	}

	filtered, err := f.listEntries(testSharedScope)
	require.NoError(t, err)
	assert.Len(t, filtered.Entries, 5)
	for _, entry := range filtered.Entries {
		assert.Equal(t, harness.PortableID(testSharedScope), entry.Scope)
	}
	assert.Equal(t, list.Findings, filtered.Findings, "filtered list changed global findings")
	unknown, err := f.listEntries("absent-scope")
	require.NoError(t, err)
	assert.Empty(t, unknown.Entries)
	assert.True(t, hasFindingCode(unknown.Findings, queryCodeScopeMissing))
	_, err = f.listEntries("Bad")
	assert.ErrorIs(t, err, skillapp.ErrScopeID)

	inspect, err := f.inspectEntry(testSharedScope + "/" + queryCurrentID)
	require.NoError(t, err)
	require.True(t, inspect.Found)
	assert.Empty(t, inspect.Findings)
	entry := inspect.Entry
	assert.Equal(t, skilldomain.EntryCurrent, entry.Condition)
	assert.Equal(t, harness.SkillSourceLocal, entry.Source.Kind)
	assert.Equal(t, harness.RelativePath(queryCurrentID), entry.Source.Path)
	assert.Equal(t, harness.ResourcePath(queryCurrentHarnessPath), entry.Path)
	assert.Equal(t, []skilldomain.PayloadResource{
		{Path: ".meta/raw.bin"},
		{Path: fixtureSkillFileName},
		{Path: "bin/run.sh", Executable: true},
	}, entry.Resources)
	digest, err := skilldomain.PayloadSHA256(currentFiles)
	require.NoError(t, err)
	assert.Equal(t, digest, entry.LockEntry.ContentSHA256)
	assert.NotEmpty(t, entry.LockEntry.DeclarationSHA256)
	assert.Equal(t, harness.RelativePath(queryCurrentID), entry.LockEntry.Destination)

	for _, check := range []struct {
		id        string
		condition skilldomain.EntryCondition
		code      string
		drift     bool
		hasLock   bool
		resources int
	}{
		{queryDriftedID, skilldomain.EntryDrifted, testCodeContentDrift, true, true, 2},
		{queryMissingID, skilldomain.EntryMissing, queryCodeResourceMissing, false, true, 0},
		{queryStaleID, skilldomain.EntryStale, testCodeDeclMismatch, false, true, 1},
		{queryUnlockedID, skilldomain.EntryUnlocked, testCodeEntryMissing, false, false, 1},
	} {
		report, err := f.inspectEntry(testSharedScope + "/" + check.id)
		require.NoError(t, err)
		require.True(t, report.Found)
		assert.Equal(t, check.condition, report.Entry.Condition, queryStatusFormat, testSharedScope, check.id, report.Entry.Condition, check.condition)
		assert.Equal(t, check.drift, report.Entry.Drift)
		assert.Equal(t, check.hasLock, report.Entry.HasLockEntry)
		assert.Len(t, report.Entry.Resources, check.resources)
		assert.True(t, hasFindingCode(report.Findings, check.code), "inspect findings missing %s: %#v", check.code, report.Findings)
	}
	missingInspect, err := f.inspectEntry(testSharedScope + "/absent")
	require.NoError(t, err)
	assert.False(t, missingInspect.Found)
	assert.True(t, hasFindingCode(missingInspect.Findings, "skill.entry_missing"))
	_, err = f.inspectEntry("invalid-key")
	assert.ErrorIs(t, err, skillapp.ErrSkillKey)
	assert.Equal(t, before, f.tree(), "read-only skill query changed tree")

	f.remove(testLockFile)
	afterRemove := f.tree()
	noLock, err := f.listEntries("")
	require.NoError(t, err)
	assert.True(t, hasFindingCode(noLock.Findings, testCodeMissingLock))
	for _, item := range noLock.Entries {
		assert.Equal(t, skilldomain.EntryUnlocked, item.Condition)
		assert.False(t, item.LockPresent)
		assert.False(t, item.LockValid)
		assert.False(t, item.HasLockEntry)
	}
	noLockInspect, err := f.inspectEntry(testSharedScope + "/" + queryCurrentID)
	require.NoError(t, err)
	assert.True(t, noLockInspect.Found)
	assert.Equal(t, skilldomain.EntryUnlocked, noLockInspect.Entry.Condition)
	assert.False(t, noLockInspect.Entry.LockPresent)
	assert.False(t, noLockInspect.Entry.LockValid)
	assert.False(t, noLockInspect.Entry.HasLockEntry)
	assert.True(t, hasFindingCode(noLockInspect.Findings, testCodeMissingLock))
	assert.Equal(t, afterRemove, f.tree(), "unlocked skill query changed tree")

	f.write(testLockFile, queryInvalidLockBytes)
	beforeInvalid := f.tree()
	invalidList, err := f.listEntries("")
	require.NoError(t, err)
	assert.True(t, hasFindingCode(invalidList.Findings, queryCodeInvalidLock))
	assert.False(t, hasFindingCode(invalidList.Findings, testCodeMissingLock), "invalid lock invented missing lock finding")
	for _, item := range invalidList.Entries {
		assert.Equal(t, skilldomain.EntryInvalid, item.Condition)
		assert.True(t, item.LockPresent)
		assert.False(t, item.LockValid)
		assert.False(t, item.HasLockEntry)
	}
	invalidInspect, err := f.inspectEntry(testSharedScope + "/" + queryCurrentID)
	require.NoError(t, err)
	assert.True(t, hasFindingCode(invalidInspect.Findings, queryCodeInvalidLock))
	assert.False(t, hasFindingCode(invalidInspect.Findings, testCodeMissingLock), "invalid lock invented missing lock finding")
	assert.Equal(t, skilldomain.EntryInvalid, invalidInspect.Entry.Condition)
	assert.True(t, invalidInspect.Entry.LockPresent)
	assert.False(t, invalidInspect.Entry.LockValid)
	assert.False(t, invalidInspect.Entry.HasLockEntry)
	assert.Equal(t, beforeInvalid, f.tree(), "invalid-lock skill query changed tree")
}

func writeQueryFiles(f *fixture, tree string, files []skilldomain.PayloadFile) {
	for _, file := range files {
		mode := os.FileMode(testFileMode)
		if file.Executable {
			mode = testExecMode
		}
		f.writeBytes(tree+"/"+file.Path, file.Content, mode)
	}
}

func queryLocalLockEntry(
	t *testing.T,
	scope harness.PortableID,
	id harness.PortableID,
	sourcePath string,
	files []skilldomain.PayloadFile,
) skilldomain.LockEntry {
	t.Helper()
	entry := harness.SkillEntry{
		ID:     id,
		Scope:  scope,
		Source: harness.SkillSource{Kind: harness.SkillSourceLocal, Path: harness.RelativePath(sourcePath)},
	}
	declaration, err := skilldomain.DeclarationSHA256(entry)
	require.NoError(t, err)
	content, err := skilldomain.PayloadSHA256(files)
	require.NoError(t, err)
	return skilldomain.LockEntry{
		Scope:             scope,
		ID:                id,
		DeclarationSHA256: declaration,
		Source:            skilldomain.Source{Type: harness.SkillSourceLocal, Path: harness.RelativePath(sourcePath)},
		Destination:       skilldomain.Destination(entry),
		ContentSHA256:     content,
	}
}
