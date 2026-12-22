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
	assert.Contains(t, stdout, "[source] create "+syncStateFolder+"/native/opencode/applied/")
	entries, err := os.ReadDir(target)
	require.NoError(t, err)
	assert.Empty(t, entries, "cross-root failure created target output")
	receiptDir := filepath.Join(f.root, syncStateFolder, applyReceiptNamespaceRoot, syncStageAdapter)
	receiptEntries, err := os.ReadDir(receiptDir)
	require.NoError(t, err)
	for _, entry := range receiptEntries {
		assert.False(t, strings.HasSuffix(entry.Name(), ".json"), "cross-root failure wrote final receipt: %s", entry.Name())
	}
}

func TestApplyLateSymlinkTargetFailureReportsCommittedBackingAndRemainingReceipt(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "partial-symlink-target"
	target := filepath.Join(f.work, targetRel)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	agentPath := filepath.Join(target, applyAgentsDir, applyArchitectFile)
	backing := symlinkTarget(t, agentPath)
	pairRoot := filepath.Dir(filepath.Dir(backing))
	oldAgent := readFile(t, agentPath)
	receiptPath := findReceiptFile(t, f.root, syncStateFolder)
	receiptBefore := readFile(t, receiptPath)

	const updatedSentinel = "PARTIAL_UPDATED_AGENT_BODY_SENTINEL"
	updatedSource := strings.Replace(f.read(syncAgentOriginRel), syncArchitectSentinel, updatedSentinel, 1)
	require.NotEqual(t, f.read(syncAgentOriginRel), updatedSource)
	f.write(syncAgentOriginRel, updatedSource)
	const reviewerSentinel = "PARTIAL_REVIEWER_BODY_SENTINEL"
	f.write("team-agents/source/reviewer.md",
		"---\ntype: Agent\nid: reviewer\ndescription: Reviewer role description\nstatus: stable\n---\n"+reviewerSentinel+"\n")
	manifest := f.read(testManifestFile)
	updatedManifest := strings.Replace(manifest,
		"      - path: source/architect.md\n",
		"      - path: source/architect.md\n      - path: source/reviewer.md\n", 1)
	require.NotEqual(t, manifest, updatedManifest)
	f.write(testManifestFile, updatedManifest)
	require.NoError(t, os.Chmod(filepath.Join(target, applyAgentsDir), 0o555))
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(target, applyAgentsDir), 0o755) })
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 2, code, "partial symlink failure exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[source] replace "+syncStateFolder+"/native/opencode/applied/")
	assert.Contains(t, stdout, "[source] create "+syncStateFolder+"/native/opencode/applied/")
	assert.Contains(t, stdout, "[target] symlink "+applyAgentsDir+"/reviewer.md")
	assert.Contains(t, stdout, "Failed (1)")
	assert.Contains(t, stdout, "Remaining (1)")
	assert.Contains(t, stdout, filepath.Base(receiptPath))
	assert.Contains(t, stderr, testErrorPrefix)
	assert.NotEqual(t, oldAgent, readFile(t, agentPath))
	assert.Contains(t, readFile(t, agentPath), updatedSentinel)
	assert.Contains(t, readFile(t, backing), updatedSentinel)
	reviewerBacking := filepath.Join(pairRoot, filepath.FromSlash(applyAgentsDir), "reviewer.md")
	assert.FileExists(t, reviewerBacking)
	assert.Contains(t, readFile(t, reviewerBacking), reviewerSentinel)
	_, err := os.Lstat(filepath.Join(target, applyAgentsDir, "reviewer.md"))
	assert.True(t, os.IsNotExist(err), "failed target symlink was created")
	assert.Equal(t, receiptBefore, readFile(t, receiptPath), "partial failure wrote final receipt")
	assert.NotContains(t, stdout+stderr, updatedSentinel)
	assert.NotContains(t, stdout+stderr, reviewerSentinel)
}
