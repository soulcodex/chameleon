package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyLateOpenCodeBudgetConflictLeavesBothRootsAndReceiptUnchanged(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "budget-target"
	target := filepath.Join(f.work, targetRel)
	writeFile(t, filepath.Join(target, applyUnrelatedPath), "UNRELATED\n")
	var builder strings.Builder
	builder.WriteString("---\ntype: Agent\nid: architect\ndescription: Architect role description\nstatus: stable\n---\n")
	for index := 0; index < 294; index++ {
		fmt.Fprintf(&builder, "line-%03d\n", index)
	}
	f.write(syncAgentOriginRel, builder.String())
	beforeRoot := treeSnapshot(t, f.root)
	beforeTarget := treeSnapshot(t, target)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testOmitRouterFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "late budget apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[markdown.over_line_limit]")
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "late budget conflict changed source or receipt")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "late budget conflict changed target")
	_, err := os.Lstat(filepath.Join(f.root, syncStateFolder, applyReceiptNamespaceRoot))
	assert.True(t, os.IsNotExist(err), "late budget conflict created receipt namespace")
}

func TestApplyCrossRootFailureReportsSourcePrefixTargetFailureAndRemainingReceipt(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "locked-target"
	target := filepath.Join(f.work, targetRel)
	require.NoError(t, os.MkdirAll(target, 0o755))
	require.NoError(t, os.Chmod(target, 0o555))
	t.Cleanup(func() { _ = os.Chmod(target, 0o755) })
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testOmitRouterFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 2, code, "cross-root failure exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[source] replace chameleon.yaml")
	assert.Contains(t, stdout, "[target] directory agents")
	assert.Contains(t, stdout, "Failed (1)")
	assert.Contains(t, stdout, "Remaining (")
	receiptFragment := syncStateFolder + "/native/opencode/"
	assert.True(t, strings.Contains(stdout, receiptFragment), "remaining report lacks receipt action: %s", stdout)
	assert.Contains(t, stderr, testErrorPrefix)
	assert.Contains(t, readFile(t, filepath.Join(f.root, testManifestFile)), "mode: inline")
	entries, err := os.ReadDir(target)
	require.NoError(t, err)
	assert.Empty(t, entries, "cross-root failure created target output")
	_, err = os.Lstat(filepath.Join(f.root, syncStateFolder, applyReceiptNamespaceRoot))
	assert.True(t, os.IsNotExist(err), "cross-root failure created hidden receipt prefix")
}
