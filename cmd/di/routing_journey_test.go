package di

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	routeradapter "github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/application/initialize"
)

const (
	testActiveRule = "---\ntype: Guidance\nstatus: stable\ndescription: Direct | writing\n" +
		"x-chameleon-when:\n  - Writing prose\n  - Reviewing\nx-chameleon-unless: []\n---\nACTIVE_BODY_SENTINEL\n"
	testNestedRule = "---\ntype: Guidance\nstatus: stable\ndescription: Nested guidance\n" +
		"x-chameleon-when: [Changing packages]\nx-chameleon-unless: [Deploying]\n---\nNESTED_BODY_SENTINEL\n"
	testDraftRule = "---\ntype: Guidance\nstatus: draft\ndescription: Draft guidance\n" +
		"x-chameleon-when: [Draft task]\nx-chameleon-unless: []\n---\nDRAFT_BODY_SENTINEL\n"
)

func routingManifest(ref, mode, rulesFolder string, entries []string, maxLines string) string {
	var builder strings.Builder
	builder.WriteString("# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/" + ref + "/schemas/chameleon.schema.json\n")
	builder.WriteString("# user manifest comment survives routing updates\n")
	builder.WriteString(testManifestAPI)
	builder.WriteString("markdown:\n  max_lines: " + maxLines + "\n")
	builder.WriteString("router:\n  mode: " + mode + "\n")
	builder.WriteString("locations:\n  rules:\n    folder: " + rulesFolder + "\n    entries:\n")
	for _, entry := range entries {
		builder.WriteString("      - path: " + entry + "\n")
	}
	builder.WriteString("mcp:\n  servers: []\n")
	return builder.String()
}

func TestRoutingFileInlineFileJourney(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	code, _, stderr := runIn(t, base, configuredInfo(testSchemaRef), testInitCommand, testHarnessDir)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("initial init = exit %d stderr %q", code, stderr)
	}
	manifest := routingManifest(testSchemaRef, testFileRouterMode, testGuidanceFolder, []string{"draft.md", testActiveFileName, "nested/other.md"}, "300")
	writeTestFile(t, filepath.Join(root, testManifestName), manifest)
	writeTestFile(t, filepath.Join(root, testGuidanceFolder, "draft.md"), testDraftRule)
	writeTestFile(t, filepath.Join(root, testGuidanceFolder, testActiveFileName), testActiveRule)
	writeTestFile(t, filepath.Join(root, testGuidanceFolder, "nested", "other.md"), testNestedRule)

	service := newInitService(t, base, testSchemaRef)
	selection := initialize.RootSelection{Explicit: true, Path: root}
	report, err := service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || report.HasConflicts() {
		t.Fatalf("first refresh = report %#v err %v", report, err)
	}
	if len(report.Committed) != 2 || report.Committed[0].Path != testAgentsName || report.Committed[1].Path != testRouterName {
		t.Fatalf("first refresh committed = %#v", report.Committed)
	}
	router := readTestFile(t, filepath.Join(root, testRouterName))
	activeLink := "[guidance/active.md](guidance/active.md)"
	nestedLink := "[guidance/nested/other.md](guidance/nested/other.md)"
	if !strings.Contains(router, activeLink) || !strings.Contains(router, nestedLink) ||
		strings.Index(router, activeLink) > strings.Index(router, nestedLink) {
		t.Fatalf("router active links/order wrong:\n%s", router)
	}
	if !strings.Contains(router, testEscapedDescription) || !strings.Contains(router, "Writing prose, Reviewing") ||
		!strings.Contains(router, "Deploying") || !strings.Contains(router, "| none |") {
		t.Fatalf("router metadata missing:\n%s", router)
	}
	for _, unwanted := range []string{"guidance/draft.md", testActiveBodySentinel, testNestedBodySentinel, testDraftBodySentinel, "guidance/guidance"} {
		if strings.Contains(router, unwanted) {
			t.Fatalf("router unexpectedly contains %q:\n%s", unwanted, router)
		}
	}
	agents := readTestFile(t, filepath.Join(root, testAgentsName))
	section := routeradapter.New().ParseAgentsSection([]byte(agents))
	if section.Malformed || !section.Present || section.Mode != testFileRouterMode {
		t.Fatalf("file mode ownership = %#v", section)
	}
	routerSum := sha256.Sum256([]byte(router))
	if section.Digest != hex.EncodeToString(routerSum[:]) {
		t.Fatalf("file digest = %q, want route sha256", section.Digest)
	}
	if readTestFile(t, filepath.Join(root, testManifestName)) != manifest {
		t.Fatal("routing refresh rewrote manifest bytes")
	}
	checkCode, checkOut, checkErr := runIn(t, base, configuredInfo(""), testCheckCommand, testRootFlag, root, testFormatFlag, testJSONName)
	if checkCode != cobracli.ExitSuccess || checkErr != "" || !strings.Contains(checkOut, testErrorsEmpty) {
		t.Fatalf("routing check = exit %d stdout %q stderr %q", checkCode, checkOut, checkErr)
	}

	beforeAgents := agents
	beforeRouter := router
	report, err = service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || report.HasConflicts() || len(report.Proposed) != 0 || len(report.Committed) != 0 {
		t.Fatalf("repeat refresh = report %#v err %v", report, err)
	}
	if readTestFile(t, filepath.Join(root, testAgentsName)) != beforeAgents ||
		readTestFile(t, filepath.Join(root, testRouterName)) != beforeRouter {
		t.Fatal("repeat refresh changed files")
	}

	inlineManifest := strings.Replace(manifest, "mode: file", "mode: inline", 1)
	writeTestFile(t, filepath.Join(root, testManifestName), inlineManifest)
	report, err = service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || report.HasConflicts() {
		t.Fatalf("inline switch = report %#v err %v", report, err)
	}
	if len(report.Committed) != 2 || report.Committed[0].Kind != "replace" || report.Committed[1].Kind != "remove" ||
		report.Committed[1].Path != testRouterName {
		t.Fatalf("inline switch committed = %#v", report.Committed)
	}
	if _, err := os.Lstat(filepath.Join(root, testRouterName)); !os.IsNotExist(err) {
		t.Fatalf("ROUTER.md survived mode switch: %v", err)
	}
	inlineAgents := readTestFile(t, filepath.Join(root, testAgentsName))
	inlineSection := routeradapter.New().ParseAgentsSection([]byte(inlineAgents))
	if inlineSection.Malformed || !inlineSection.Present || inlineSection.Mode != "inline" ||
		strings.Count(inlineAgents, testStartMarker) != 1 {
		t.Fatalf("inline ownership = %#v agents=%q", inlineSection, inlineAgents)
	}
	if !strings.Contains(inlineAgents, activeLink) || strings.Contains(inlineAgents, testActiveBodySentinel) ||
		readTestFile(t, filepath.Join(root, testManifestName)) != inlineManifest {
		t.Fatalf("inline agents or manifest wrong:\n%s", inlineAgents)
	}
	beforeInline := inlineAgents
	report, err = service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || report.HasConflicts() || len(report.Proposed) != 0 {
		t.Fatalf("repeat inline = report %#v err %v", report, err)
	}
	if readTestFile(t, filepath.Join(root, testAgentsName)) != beforeInline {
		t.Fatal("repeat inline changed AGENTS")
	}

	writeTestFile(t, filepath.Join(root, testManifestName), manifest)
	report, err = service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || report.HasConflicts() {
		t.Fatalf("file switch = report %#v err %v", report, err)
	}
	if len(report.Committed) != 2 || report.Committed[0].Path != testAgentsName ||
		report.Committed[1].Kind != "create" || report.Committed[1].Path != testRouterName {
		t.Fatalf("file switch committed = %#v", report.Committed)
	}
	finalRouter := readTestFile(t, filepath.Join(root, testRouterName))
	if !strings.Contains(finalRouter, activeLink) || strings.Contains(finalRouter, testActiveBodySentinel) {
		t.Fatalf("restored router wrong:\n%s", finalRouter)
	}
	finalAgents := readTestFile(t, filepath.Join(root, testAgentsName))
	if strings.Count(finalAgents, testStartMarker) != 1 ||
		routeradapter.New().ParseAgentsSection([]byte(finalAgents)).Mode != testFileRouterMode {
		t.Fatalf("restored AGENTS ownership wrong:\n%s", finalAgents)
	}

	writeTestFile(t, filepath.Join(root, testRouterName), finalRouter+"TAMPERED\n")
	beforeTamper := treeSnapshot(t, root)
	report, err = service.RefreshRouting(context.Background(), initialize.RefreshRequest{Selection: selection})
	if err != nil || !report.HasConflicts() || len(report.Conflicts) != 1 ||
		report.Conflicts[0].Code != testRouterModifiedCode || report.Conflicts[0].Path != testRouterName {
		t.Fatalf("edited router = report %#v err %v", report, err)
	}
	if afterTamper := treeSnapshot(t, root); !reflect.DeepEqual(beforeTamper, afterTamper) {
		t.Fatalf("edited router conflict changed tree")
	}
}
