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

	unknownField := strings.Replace(validReceipt, `"schema_version":1`, `"schema_version":1,"unknown":true`, 1)
	require.NotEqual(t, validReceipt, unknownField)
	require.NoError(t, os.WriteFile(receiptPath, []byte(unknownField), 0o644))
	beforeSource := treeSnapshot(t, f.root)
	beforeTarget := treeSnapshot(t, filepath.Join(f.work, targetRel))
	for _, command := range []string{testCheck, testDoctorName} {
		code, stdout, stderr = f.run(
			command, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 1, code, "%s malformed receipt exit=%d stdout=%q stderr=%q", command, code, stdout, stderr)
		assert.Contains(t, stdout, "[opencode.receipt_invalid]")
		assert.Contains(t, stdout, syncStateFolder+"/native/opencode/")
		assert.Equal(t, beforeSource, treeSnapshot(t, f.root), testChangedHarness, command)
		assert.Equal(t, beforeTarget, treeSnapshot(t, filepath.Join(f.work, targetRel)), testChangedTarget, command)
		assert.Equal(t, unknownField, readFile(t, receiptPath), "%s rewrote malformed receipt", command)
	}
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "malformed receipt apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[opencode.receipt_invalid]")
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "malformed receipt apply changed harness")
	assert.Equal(t, beforeTarget, treeSnapshot(t, filepath.Join(f.work, targetRel)), "malformed receipt apply changed target")
	assert.Equal(t, unknownField, readFile(t, receiptPath), "malformed receipt apply rewrote receipt")

	mismatched := strings.Replace(validReceipt,
		strings.Split(validReceipt, `"identity_sha256":"`)[1][:64],
		strings.Repeat("0", 64), 1)
	require.NotEqual(t, validReceipt, mismatched)
	require.NoError(t, os.WriteFile(receiptPath, []byte(mismatched), 0o644))
	beforeSource = treeSnapshot(t, f.root)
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
