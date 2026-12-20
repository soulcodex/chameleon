package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	preservationOwnedDirRel = syncChameleonName + "/" + syncHarnessFolder
	preservationStageRoot   = "."
)

func TestSyncPreservesSemanticallyEqualFormattedReceipt(t *testing.T) {
	f := newSyncFixture(t)
	installedBefore := installedSnapshot(f)
	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, syncInitialExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)

	receiptPath := f.stagePath(syncReceiptName)
	original := []byte(readFile(t, receiptPath))
	infoBefore, err := os.Lstat(receiptPath)
	require.NoError(t, err)
	modeBefore := infoBefore.Mode().Perm()
	var decoded any
	require.NoError(t, json.Unmarshal(original, &decoded))
	formatted, err := json.MarshalIndent(decoded, "", "  ")
	require.NoError(t, err)
	formatted = append(formatted, '\n')
	require.NotEqual(t, string(original), string(formatted))
	require.NoError(t, os.WriteFile(receiptPath, formatted, modeBefore))
	infoFormatted, err := os.Lstat(receiptPath)
	require.NoError(t, err)
	require.Equal(t, modeBefore, infoFormatted.Mode().Perm())

	formattedTree := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "formatted receipt sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, formattedTree, treeSnapshot(t, f.root), "formatted receipt no-op changed tree or modes")
	assert.Equal(t, string(formatted), readFile(t, receiptPath))
	infoAfter, err := os.Lstat(receiptPath)
	require.NoError(t, err)
	assert.Equal(t, modeBefore, infoAfter.Mode().Perm())
	assertInstalledPreserved(t, f, installedBefore)
}

func TestSyncRefusesOwnedStageModeDrift(t *testing.T) {
	f := newSyncFixture(t)
	installedBefore := installedSnapshot(f)
	cases := []struct {
		name string
		rel  string
		mode os.FileMode
	}{
		{name: "file executable bit", rel: syncNativeConfigName, mode: 0o755},
		{name: "owned directory", rel: preservationOwnedDirRel, mode: 0o750},
		{name: "stage root", rel: preservationStageRoot, mode: 0o750},
		{name: "receipt file", rel: syncReceiptName, mode: 0o600},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			require.NoError(t, os.RemoveAll(filepath.Join(f.root, syncStateFolder)))
			code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
			require.Equal(t, 0, code, "fresh sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			require.NoError(t, os.Chmod(f.stagePath(testCase.rel), testCase.mode))
			drifted := treeSnapshot(t, f.root)

			code, stdout, stderr = f.run(testSyncCommand, testDryRunFlag, testRootFlag, syncHarnessDir)
			require.Equal(t, 1, code, "dry-run drift exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, "["+codeStageChanged+"]")
			assert.Contains(t, stdout, syncCommittedZero)
			assert.Equal(t, drifted, treeSnapshot(t, f.root), "dry-run drift changed protected tree")
			assertInstalledPreserved(t, f, installedBefore)

			code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
			require.Equal(t, 1, code, "real drift exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, "["+codeStageChanged+"]")
			assert.Contains(t, stdout, syncCommittedZero)
			assert.Equal(t, drifted, treeSnapshot(t, f.root), "real drift changed protected tree")
			assertInstalledPreserved(t, f, installedBefore)
		})
	}
}

func TestSyncRefusesMalformedOwnershipReceipt(t *testing.T) {
	f := newSyncFixture(t)
	installedBefore := installedSnapshot(f)
	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, syncInitialExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)
	receiptPath := f.stagePath(syncReceiptName)
	original := []byte(readFile(t, receiptPath))
	const receiptSecretMarker = "STAGE_RECEIPT_SECRET_MARKER"
	mutate := func(change func(map[string]any)) []byte {
		t.Helper()
		var object map[string]any
		require.NoError(t, json.Unmarshal(original, &object))
		change(object)
		encoded, err := json.Marshal(object)
		require.NoError(t, err)
		return append(encoded, '\n')
	}
	raw := string(original)
	cases := []struct {
		name   string
		mutate func() []byte
	}{
		{
			name: "unknown member",
			mutate: func() []byte {
				return mutate(func(object map[string]any) { object["unknown"] = receiptSecretMarker })
			},
		},
		{
			name: "duplicate member",
			mutate: func() []byte {
				return []byte(strings.Replace(
					raw, `"schema_version":2`, `"schema_version":2,"schema_version":2`, 1,
				))
			},
		},
		{
			name: "nested duplicate member",
			mutate: func() []byte {
				return []byte(strings.Replace(
					raw, receiptFirstFilePrefix,
					receiptFirstFilePrefix+receiptSecretMarker+`","path":"`, 1,
				))
			},
		},
		{
			name: "escaped nested duplicate member",
			mutate: func() []byte {
				return []byte(strings.Replace(
					raw, receiptFirstFilePrefix,
					receiptFirstFilePrefix+receiptSecretMarker+`","\u0070ath":"`, 1,
				))
			},
		},
		{
			name: "invalid UTF-8",
			mutate: func() []byte {
				return []byte(strings.Replace(
					raw, `"profile":"work"`,
					`"profile":"`+receiptSecretMarker+"\xff\"", 1,
				))
			},
		},
		{
			name: "trailing value",
			mutate: func() []byte {
				return []byte(strings.TrimSuffix(raw, "\n") + ` "` + receiptSecretMarker + `"` + "\n")
			},
		},
		{
			name: "fractional numeric mode",
			mutate: func() []byte {
				return mutate(func(object map[string]any) { object["root_mode"] = 448.5 })
			},
		},
		{
			name: "escaping file path",
			mutate: func() []byte {
				return mutate(func(object map[string]any) {
					files, ok := object["files"].([]any)
					require.True(t, ok)
					first, ok := files[0].(map[string]any)
					require.True(t, ok)
					first["path"] = "../escape"
				})
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			mutated := testCase.mutate()
			require.NotEqual(t, string(original), string(mutated), "fixture mutation did not change receipt")
			require.NoError(t, os.WriteFile(receiptPath, mutated, 0o644))
			invalidTree := treeSnapshot(t, f.root)
			code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
			require.Equal(t, 1, code, "invalid receipt exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, "["+codeStageReceipt+"]")
			assert.Contains(t, stdout, syncCommittedZero)
			assert.NotContains(t, stdout, receiptSecretMarker)
			assert.NotContains(t, stderr, receiptSecretMarker)
			assert.Equal(t, invalidTree, treeSnapshot(t, f.root), "invalid receipt refusal changed tree")
			assertInstalledPreserved(t, f, installedBefore)
			require.NoError(t, os.WriteFile(receiptPath, original, 0o644))
		})
	}
}
