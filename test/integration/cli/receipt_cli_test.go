package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckAndApplyRefuseMalformedAndMismatchedReceiptWithoutWrites(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "receipt-error-target"
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyExitFormat, code, stdout, stderr)
	receiptPath := findReceiptFile(t, f.root, syncStateFolder)
	validReceipt := readFile(t, receiptPath)
	const receiptSecretMarker = "RECEIPT_SECRET_MARKER"

	mutatedReceipts := []struct {
		name    string
		content string
	}{
		{
			name: "unknown field",
			content: strings.Replace(
				validReceipt, `"schema_version":1`,
				`"schema_version":1,"unknown":"`+receiptSecretMarker+`"`, 1,
			),
		},
		{
			name: "nested duplicate",
			content: strings.Replace(
				validReceipt, receiptFirstFilePrefix,
				receiptFirstFilePrefix+receiptSecretMarker+`","path":"`, 1,
			),
		},
		{
			name: "escaped nested duplicate",
			content: strings.Replace(
				validReceipt, receiptFirstFilePrefix,
				receiptFirstFilePrefix+receiptSecretMarker+`","\u0070ath":"`, 1,
			),
		},
		{
			name: "invalid UTF-8",
			content: strings.Replace(
				validReceipt, `"profile":"work"`,
				`"profile":"`+receiptSecretMarker+"\xff\"", 1,
			),
		},
		{
			name:    "trailing value",
			content: strings.TrimSuffix(validReceipt, "\n") + ` "` + receiptSecretMarker + `"` + "\n",
		},
	}
	for _, testCase := range mutatedReceipts {
		t.Run(testCase.name, func(t *testing.T) {
			require.NotEqual(t, validReceipt, testCase.content, "fixture mutation did not change receipt")
			require.NoError(t, os.WriteFile(receiptPath, []byte(testCase.content), 0o644))
			beforeSource := treeSnapshot(t, f.root)
			beforeTarget := treeSnapshot(t, filepath.Join(f.work, targetRel))
			for _, command := range []string{testCheck, testDoctorName} {
				code, stdout, stderr = f.run(
					command, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
				)
				require.Equal(t, 1, code, "%s malformed receipt exit=%d stdout=%q stderr=%q", command, code, stdout, stderr)
				require.Empty(t, stderr)
				assert.Contains(t, stdout, "[opencode.receipt_invalid]")
				assert.Contains(t, stdout, syncStateFolder+"/native/opencode/")
				assert.NotContains(t, stdout, receiptSecretMarker)
				assert.Equal(t, beforeSource, treeSnapshot(t, f.root), testChangedHarness, command)
				assert.Equal(t, beforeTarget, treeSnapshot(t, filepath.Join(f.work, targetRel)), testChangedTarget, command)
				assert.Equal(t, testCase.content, readFile(t, receiptPath), "%s rewrote malformed receipt", command)
			}
			code, stdout, stderr = f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "malformed receipt apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Contains(t, stdout, "[opencode.receipt_invalid]")
			assert.Contains(t, stdout, syncStateFolder+"/native/opencode/")
			assert.NotContains(t, stdout, receiptSecretMarker)
			assert.NotContains(t, stderr, receiptSecretMarker)
			assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "malformed receipt apply changed harness")
			assert.Equal(t, beforeTarget, treeSnapshot(t, filepath.Join(f.work, targetRel)), "malformed receipt apply changed target")
			assert.Equal(t, testCase.content, readFile(t, receiptPath), "malformed receipt apply rewrote receipt")
		})
	}

	mismatched := strings.Replace(validReceipt,
		strings.Split(validReceipt, `"identity_sha256":"`)[1][:64],
		strings.Repeat("0", 64), 1)
	require.NotEqual(t, validReceipt, mismatched)
	require.NoError(t, os.WriteFile(receiptPath, []byte(mismatched), 0o644))
	beforeSource := treeSnapshot(t, f.root)
	beforeTarget := treeSnapshot(t, filepath.Join(f.work, targetRel))
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "mismatched receipt check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[opencode.receipt_mismatch]")
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "mismatched receipt check changed harness")
	assert.Equal(t, beforeTarget, treeSnapshot(t, filepath.Join(f.work, targetRel)), "mismatched receipt check changed target")
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "mismatched receipt apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[opencode.receipt_mismatch]")
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "mismatched receipt apply changed harness")
	assert.Equal(t, beforeTarget, treeSnapshot(t, filepath.Join(f.work, targetRel)), "mismatched receipt apply changed target")
	assert.Equal(t, mismatched, readFile(t, receiptPath), "mismatched receipt apply rewrote receipt")
}
