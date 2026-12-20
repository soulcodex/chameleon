package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testHashA               = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testHashB               = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	duplicateLock           = `{"schema_version":1,"entries":[{"scope":"shared","id":"review","declaration_sha256":"` + testHashA + `","source":{"type":"local","path":"review"},"destination":"review","content_sha256":"` + testHashB + `"},{"scope":"shared","id":"review","declaration_sha256":"` + testHashA + `","source":{"type":"local","path":"review"},"destination":"review","content_sha256":"` + testHashB + `"}]}` + "\n"
	duplicateKeyLock        = `{"schema_version":1,"schema_version":1,"entries":[]}` + "\n"
	unknownFieldLock        = `{"schema_version":1,"entries":[],"extra":"LOCK_SECRET_MARKER"}` + "\n"
	nestedDuplicateKeyLock  = `{"schema_version":1,"entries":[{"scope":"shared","id":"review","source":{"type":"local","path":"LOCK_SECRET_MARKER","type":"git"}}]}` + "\n"
	escapedDuplicateKeyLock = `{"schema_version":1,"entries":[{"source":{"type":"local","path":"LOCK_SECRET_MARKER","\u0070ath":"other"}}]}` + "\n"
	invalidUTF8Lock         = "{\"schema_version\":1,\"entries\":[{\"source\":{\"type\":\"local\",\"path\":\"LOCK_SECRET_MARKER\xff\"}}]}\n"
	trailingLock            = `{"schema_version":1,"entries":[]} "LOCK_SECRET_MARKER"` + "\n"
	preciseVersionLock      = `{"schema_version":1.0000000000000000000000000000000000000000000000000001,"entries":[]}` + "\n"
	largeExponentLock       = `{"schema_version":1e1000,"entries":[]}` + "\n"
	malformedExponentLock   = `{"schema_version":1e,"entries":[]}` + "\n"
	lockInvalidJSONCode     = "lock.invalid_json"
	lockDuplicateKeyCode    = "lock.duplicate_key"
	lockSchemaInvalidCode   = "lock.schema_invalid"
)

func TestLockGeneratesCanonicalEmptyLockForEmptyHarness(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, "api_version: chameleon.soulcodex.link/v1alpha\n", testFileMode)
	before := f.tree()
	report, err := f.lock(true)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "dry empty lock report=%#v", report)
	assert.Equal(t, before, f.tree(), "dry-run lock changed tree")
	require.Len(t, report.Proposed, 1)
	assert.Equal(t, "create "+testLockFile, string(report.Proposed[0].Kind)+" "+report.Proposed[0].Path)

	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "empty lock report=%#v", report)
	assert.Equal(t, emptyLockJSON(), f.read(testLockFile))
	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts())
	assert.Empty(t, report.Committed, "no-op empty lock rewrote bytes")
	checkReport := f.check()
	assert.False(t, checkReport.HasErrors(), "empty harness check errors=%#v", checkReport.Errors)
}

func TestLockRefusesNonRegularLockWithoutOverwrite(t *testing.T) {
	f := prepareResourceFixture(t)
	require.NoError(t, os.Remove(filepath.Join(f.root, testLockFile)))
	require.NoError(t, os.Mkdir(filepath.Join(f.root, testLockFile), testSkillDirMode))
	before := f.tree()
	report, err := f.lock(false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "non-regular lock report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "lock.not_regular"))
	assert.Equal(t, before, f.tree(), "non-regular lock refusal changed tree")
}

func TestLockRefusesMalformedDuplicateAndUnknownLockWithoutOverwrite(t *testing.T) {
	cases := []struct {
		name     string
		content  string
		wantCode string
	}{
		{name: "invalid json", content: `{"schema_version":`, wantCode: lockInvalidJSONCode},
		{name: "duplicate keys", content: duplicateKeyLock, wantCode: lockDuplicateKeyCode},
		{name: "nested duplicate keys", content: nestedDuplicateKeyLock, wantCode: lockDuplicateKeyCode},
		{name: "escaped duplicate keys", content: escapedDuplicateKeyLock, wantCode: lockDuplicateKeyCode},
		{name: "invalid UTF-8", content: invalidUTF8Lock, wantCode: lockInvalidJSONCode},
		{name: "trailing input", content: trailingLock, wantCode: lockInvalidJSONCode},
		{name: "precise schema version", content: preciseVersionLock, wantCode: lockSchemaInvalidCode},
		{name: "large exponent schema version", content: largeExponentLock, wantCode: lockSchemaInvalidCode},
		{name: "malformed exponent", content: malformedExponentLock, wantCode: lockInvalidJSONCode},
		{name: "unknown field", content: unknownFieldLock, wantCode: lockSchemaInvalidCode},
		{name: "duplicate scope id", content: duplicateLock, wantCode: "lock.duplicate_entry"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := prepareResourceFixture(t)
			f.write(testLockFile, testCase.content)
			before := f.tree()
			checkReport := f.check()
			matched := false
			for _, finding := range checkReport.Errors {
				assert.NotContains(t, finding.Message, "LOCK_SECRET_MARKER")
				assert.NotContains(t, finding.Fix, "LOCK_SECRET_MARKER")
				if finding.Code == testCase.wantCode {
					matched = true
					assert.Equal(t, testLockFile, finding.Path, "check finding path for %s", testCase.name)
				}
			}
			assert.True(t, matched, "check errors=%#v want %s", checkReport.Errors, testCase.wantCode)
			report, err := f.lock(false)
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "lock accepted invalid lock bytes")
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode), testConflictFormat, report.Conflicts)
			assert.Equal(t, before, f.tree(), "refused lock overwrote invalid bytes")
			assert.Equal(t, testCase.content, f.read(testLockFile))
		})
	}
}
