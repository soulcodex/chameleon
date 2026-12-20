package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckVerifiesReceiptOutputWhileApplyDryRunPreviewsCanonicalFreshness(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "freshness-target"
	target := filepath.Join(f.work, targetRel)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyExitFormat, code, stdout, stderr)
	agentSource := f.read(syncAgentOriginRel)
	updatedSource := strings.Replace(agentSource, syncArchitectSentinel, applyArchitectUpdatedSentinel, 1)
	require.NotEqual(t, agentSource, updatedSource)
	f.write(syncAgentOriginRel, updatedSource)

	beforeSource := treeSnapshot(t, f.root)
	beforeTarget := treeSnapshot(t, target)
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "check after canonical edit exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.NotContains(t, stdout, applyDiagnosticPrefix)
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), applyCheckChangedTarget)
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "check changed harness")

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "dry-run freshness exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "replace agents/architect.md")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "dry-run preview changed target")
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "dry-run preview changed harness")
	assert.NotContains(t, readFile(t, filepath.Join(target, applyAgentsDir, applyArchitectFile)), applyArchitectUpdatedSentinel)

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "real freshness apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, readFile(t, filepath.Join(target, applyAgentsDir, applyArchitectFile)), applyArchitectUpdatedSentinel)
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-apply check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
}
