package di

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func sectionLineCount(t *testing.T, agents string) int {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(agents, "\n"), "\n")
	start, end := -1, -1
	for index, line := range lines {
		if line == testStartMarker {
			start = index
		}
		if line == testEndMarker {
			end = index
		}
	}
	if start < 0 || end <= start {
		t.Fatalf("AGENTS section markers not found:\n%s", agents)
	}
	return end - start + 1
}

func TestProposedMarkdownBudgetAtLimitOverAndNull(t *testing.T) {
	baselineBase := t.TempDir()
	code, _, stderr := runIn(t, baselineBase, configuredInfo(testSchemaRef), testInitCommand, "baseline")
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("baseline init = exit %d stderr %q", code, stderr)
	}
	baselineAgents := readTestFile(t, filepath.Join(baselineBase, "baseline", testAgentsName))
	sectionLines := sectionLineCount(t, baselineAgents)

	atLimitBase := t.TempDir()
	atLimitRoot := filepath.Join(atLimitBase, testHarnessDir)
	atLimitLines := harness.DefaultMarkdownMaxLines - sectionLines
	writeTestFile(t, filepath.Join(atLimitRoot, testAgentsName), strings.Repeat(testOutsideLine, atLimitLines))
	code, _, stderr = runIn(t, atLimitBase, configuredInfo(testSchemaRef), testInitCommand, testHarnessDir)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("at-limit init = exit %d stderr %q", code, stderr)
	}
	atLimitAgents := readTestFile(t, filepath.Join(atLimitRoot, testAgentsName))
	if count := harness.CountPhysicalLines([]byte(atLimitAgents)); count != harness.DefaultMarkdownMaxLines {
		t.Fatalf("at-limit AGENTS lines = %d, want %d", count, harness.DefaultMarkdownMaxLines)
	}
	checkCode, checkOut, checkErr := runIn(t, atLimitBase, configuredInfo(""), testCheckCommand, testRootFlag, atLimitRoot, testFormatFlag, testJSONName)
	if checkCode != cobracli.ExitSuccess || checkErr != "" || !strings.Contains(checkOut, testErrorsEmpty) {
		t.Fatalf("at-limit check = exit %d stdout %q stderr %q", checkCode, checkOut, checkErr)
	}

	overBase := t.TempDir()
	overRoot := filepath.Join(overBase, testHarnessDir)
	overLines := harness.DefaultMarkdownMaxLines + 1 - sectionLines
	writeTestFile(t, filepath.Join(overRoot, testAgentsName), strings.Repeat(testOutsideLine, overLines))
	beforeOver := treeSnapshot(t, overRoot)
	code, stdout, stderr := runIn(t, overBase, configuredInfo(testSchemaRef), testInitCommand, testHarnessDir)
	if code != cobracli.ExitFindings || stderr != "" || !strings.Contains(stdout, "[markdown.over_line_limit] AGENTS.md") {
		t.Fatalf("over-limit init = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "301") || !strings.Contains(stdout, "300") {
		t.Fatalf("over-limit conflict omitted counts:\n%s", stdout)
	}
	if afterOver := treeSnapshot(t, overRoot); !reflect.DeepEqual(beforeOver, afterOver) {
		t.Fatal("over-limit refusal changed tree")
	}

	nullBase := t.TempDir()
	nullRoot := filepath.Join(nullBase, testHarnessDir)
	code, _, stderr = runIn(t, nullBase, configuredInfo(testSchemaRef), testInitCommand, testHarnessDir)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("null setup init = exit %d stderr %q", code, stderr)
	}
	nullManifest := routingManifest(testSchemaRef, testFileRouterMode, testRulesFolderName, []string{testActiveFileName}, "null")
	writeTestFile(t, filepath.Join(nullRoot, testManifestName), nullManifest)
	writeTestFile(t, filepath.Join(nullRoot, testRulesFolderName, testActiveFileName), testActiveRule)
	initialAgents := readTestFile(t, filepath.Join(nullRoot, testAgentsName))
	oversizedAgents := initialAgents + strings.Repeat("oversized outside line\n", 400)
	writeTestFile(t, filepath.Join(nullRoot, testAgentsName), oversizedAgents)
	service := newInitService(t, nullBase, testSchemaRef)
	selection := initialize.RootSelection{Explicit: true, Path: nullRoot}
	report, err := service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || report.HasConflicts() {
		t.Fatalf("null refresh = report %#v err %v", report, err)
	}
	if len(report.Committed) != 2 || readTestFile(t, filepath.Join(nullRoot, testManifestName)) != nullManifest {
		t.Fatalf("null refresh committed = %#v", report.Committed)
	}
	updatedAgents := readTestFile(t, filepath.Join(nullRoot, testAgentsName))
	if harness.CountPhysicalLines([]byte(updatedAgents)) <= harness.DefaultMarkdownMaxLines ||
		!strings.Contains(updatedAgents, strings.Repeat("oversized outside line\n", 400)) {
		t.Fatal("null refresh did not preserve oversized outside AGENTS content")
	}
	router := readTestFile(t, filepath.Join(nullRoot, testRouterName))
	if !strings.Contains(router, "[rules/active.md](rules/active.md)") {
		t.Fatalf("null refresh router missing active rule:\n%s", router)
	}
	checkCode, checkOut, checkErr = runIn(t, nullBase, configuredInfo(""), testCheckCommand, testRootFlag, nullRoot, testFormatFlag, testJSONName)
	if checkCode != cobracli.ExitSuccess || checkErr != "" || !strings.Contains(checkOut, testErrorsEmpty) {
		t.Fatalf("null check = exit %d stdout %q stderr %q", checkCode, checkOut, checkErr)
	}

	writeTestFile(t, filepath.Join(nullRoot, testRouterName), router+"OWNERSHIP_TAMPER\n")
	beforeTamper := treeSnapshot(t, nullRoot)
	report, err = service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || !report.HasConflicts() || report.Conflicts[0].Code != testRouterModifiedCode {
		t.Fatalf("null ownership conflict = report %#v err %v", report, err)
	}
	if afterTamper := treeSnapshot(t, nullRoot); !reflect.DeepEqual(beforeTamper, afterTamper) {
		t.Fatal("null ownership conflict changed tree")
	}
}
