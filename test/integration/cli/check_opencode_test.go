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

type checkJSONReport struct {
	Errors []struct {
		Code string `json:"code"`
		Path string `json:"path"`
	} `json:"errors"`
	Warnings []struct {
		Code string `json:"code"`
		Path string `json:"path"`
	} `json:"warnings"`
}

func runJSONCheck(t *testing.T, f *syncFixture, command, targetRel string) (int, checkJSONReport, string) {
	t.Helper()
	code, stdout, stderr := f.run(
		command, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel, testFormatFlag, mcpJSONFormat,
	)
	require.Empty(t, stderr)
	var report checkJSONReport
	require.NoError(t, json.Unmarshal([]byte(stdout), &report), "%s JSON output invalid: %q", command, stdout)
	return code, report, stdout
}

func TestCheckDoctorReportMissingModifiedOwnedOutputAndAmbiguityReadOnly(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "checked-target"
	target := filepath.Join(f.work, targetRel)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyExitFormat, code, stdout, stderr)
	agentPath := filepath.Join(target, applyAgentsDir, applyArchitectFile)
	originalAgent := readFile(t, agentPath)
	agentLink := symlinkTarget(t, agentPath)
	require.NoError(t, os.Remove(agentPath))
	beforeRoot := treeSnapshot(t, f.root)
	beforeTarget := rawTreeSnapshot(t, target)
	code, checkReport, checkOutput := runJSONCheck(t, f, testCheck, targetRel)
	require.Equal(t, 1, code)
	doctorCode, doctorReport, doctorOutput := runJSONCheck(t, f, testDoctorName, targetRel)
	require.Equal(t, 1, doctorCode)
	assert.Equal(t, checkOutput, doctorOutput, "check and doctor reports differ")
	assert.Equal(t, checkReport, doctorReport)
	require.NotEmpty(t, checkReport.Errors)
	assert.Equal(t, applyOwnedMissingCode, checkReport.Errors[0].Code)
	assert.Equal(t, applyArchitectDiagnosticPath, checkReport.Errors[0].Path)
	assert.NotNil(t, checkReport.Warnings)
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "missing-output check changed harness")
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "missing-output check changed target")

	require.NoError(t, os.Symlink(agentLink, agentPath))
	require.NoError(t, os.WriteFile(agentLink, []byte(originalAgent+"DRIFT\n"), 0o644))
	beforeTarget = rawTreeSnapshot(t, target)
	beforeRoot = treeSnapshot(t, f.root)
	beforeBacking := readFile(t, agentLink)
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "modified check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyOwnedModifiedFinding)
	assert.Contains(t, stdout, applyArchitectDiagnosticPath)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "modified-output check changed target")
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "modified-output check changed harness")
	assert.Equal(t, beforeBacking, readFile(t, agentLink), "modified-output check repaired backing")

	require.NoError(t, os.WriteFile(agentLink, []byte(originalAgent), 0o644))
	writeFile(t, filepath.Join(target, "opencode.json"), "{}\n")
	beforeTarget = rawTreeSnapshot(t, target)
	beforeRoot = treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "ambiguous check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[opencode.config_ambiguous]")
	assert.Contains(t, stdout, applyLogicalNamespace)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "ambiguous check changed target")
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "ambiguous check changed harness")
}

func TestCheckAcceptsNoReceiptCleanStateWithoutWrites(t *testing.T) {
	f := newSyncFixture(t)
	beforeRoot := treeSnapshot(t, f.root)
	code, stdout, stderr := f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, "absent-check-target",
		testFormatFlag, mcpJSONFormat,
	)
	require.Equal(t, 0, code, "absent target check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	var report checkJSONReport
	require.NoError(t, json.Unmarshal([]byte(stdout), &report))
	assert.Empty(t, report.Errors)
	for _, warning := range report.Warnings {
		assert.False(t, strings.HasPrefix(warning.Code, "opencode."), "unexpected adapter warning: %#v", warning)
	}
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "absent target check changed harness")
	_, err := os.Lstat(filepath.Join(f.work, "absent-check-target"))
	assert.True(t, os.IsNotExist(err), "check created absent target root")

	targetRel := "unrelated-check-target"
	target := filepath.Join(f.work, targetRel)
	writeFile(t, filepath.Join(target, syncNativeConfigName), `{"unrelated": true}`+"\n")
	writeFile(t, filepath.Join(target, applyUnrelatedPath), "UNRELATED\n")
	beforeTarget := treeSnapshot(t, target)
	for _, command := range []string{testCheck, testDoctorName} {
		code, stdout, stderr = f.run(
			command, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 0, code, "%s clean state exit=%d stdout=%q stderr=%q", command, code, stdout, stderr)
		assert.NotContains(t, stdout, applyDiagnosticPrefix)
		assert.Equal(t, beforeTarget, treeSnapshot(t, target), "%s changed clean target", command)
		assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), testChangedHarness, command)
	}
}

func TestCheckAndApplyReportShadowWarningWithoutInspectingOutsideSources(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "shadow-target"
	target := filepath.Join(f.work, targetRel)
	outside := filepath.Join(f.work, "outside-shadow")
	writeFile(t, filepath.Join(outside, "other", applySharedTool, skillQuerySkillFileName),
		"---\nname: Outside\n---\n# Outside\n")
	config := `{
  // preserve extra skill sources
  "skills": ["` + filepath.ToSlash(outside) + `", "https://example.invalid/skills.json", "~/external", "../relative"]
}
`
	writeFile(t, filepath.Join(target, syncNativeConfigName), config)
	beforeTarget := treeSnapshot(t, target)
	beforeOutside := treeSnapshot(t, outside)
	beforeRoot := treeSnapshot(t, f.root)
	code, stdout, stderr := f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "shadow check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "[opencode.skill_source_warning]")
	assert.Contains(t, stdout, "native/opencode/opencode.jsonc#skills")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "shadow check changed target")
	assert.Equal(t, beforeOutside, treeSnapshot(t, outside), "shadow check changed outside source")
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "shadow check changed harness")

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "shadow apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, "Warnings (1):")
	assert.Contains(t, stdout, "[opencode.skill_source_warning]")
	appliedConfig := readFile(t, filepath.Join(target, syncNativeConfigName))
	assert.Contains(t, appliedConfig, "// preserve extra skill sources")
	assert.Contains(t, appliedConfig, `"https://example.invalid/skills.json"`)
	assert.Equal(t, beforeOutside, treeSnapshot(t, outside), "apply changed outside source")
	code, report, _ := runJSONCheck(t, f, testCheck, targetRel)
	require.Equal(t, 0, code)
	adapterWarnings := make([]struct {
		Code string `json:"code"`
		Path string `json:"path"`
	}, 0)
	for _, warning := range report.Warnings {
		if strings.HasPrefix(warning.Code, "opencode.") {
			adapterWarnings = append(adapterWarnings, warning)
		}
	}
	require.Len(t, adapterWarnings, 1)
	assert.Equal(t, "opencode.skill_source_warning", adapterWarnings[0].Code)
	assert.Equal(t, "native/opencode/opencode.jsonc#skills", adapterWarnings[0].Path)
}

func TestApplyInspectsConfinedExtraSkillSourceAndRefusesIDCollision(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "confined-skill-target"
	target := filepath.Join(f.work, targetRel)
	extraRoot := filepath.Join(target, "extra-skills")
	writeFile(t, filepath.Join(extraRoot, "nested", applySharedTool, skillQuerySkillFileName),
		"---\nname: Display Only\n---\n# Confined\n")
	config := `{"skills":["` + filepath.ToSlash(extraRoot) + `"]}`
	writeFile(t, filepath.Join(target, syncNativeConfigName), config)
	beforeTarget := treeSnapshot(t, target)
	beforeRoot := treeSnapshot(t, f.root)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "confined source apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyCollisionFinding)
	assert.Contains(t, stdout, "native/opencode/extra-skills/nested/shared-tool/SKILL.md")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "confined collision changed target")
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "confined collision changed harness")

	// JSON error output keeps normal mutation report shape and no config values.
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		testFormatFlag, mcpJSONFormat,
	)
	require.Equal(t, 1, code, "json conflict exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	var mutation struct {
		Conflicts []struct {
			Code string `json:"code"`
			Path string `json:"path"`
		} `json:"conflicts"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &mutation))
	require.NotEmpty(t, mutation.Conflicts)
	assert.Equal(t, applyCollisionCode, mutation.Conflicts[0].Code)
	assert.False(t, strings.Contains(stdout, "confined-skill-target"), "conflict report leaked target path")
}
