package di

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/application/initialize"
)

func setupOwnedInlineHarness(t *testing.T, base string) (string, *initialize.Service) {
	t.Helper()
	code, _, stderr := runIn(t, base, configuredInfo(testSchemaRef), testInitCommand, testHarnessDir, "--omit-router-file")
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("inline init setup = exit %d stderr %q", code, stderr)
	}
	root := filepath.Join(base, testHarnessDir)
	manifest := routingManifest(testSchemaRef, "inline", testRulesFolderName, []string{testActiveFileName}, "300")
	writeTestFile(t, filepath.Join(root, testManifestName), manifest)
	writeTestFile(t, filepath.Join(root, testRulesFolderName, testActiveFileName), testActiveRule)
	service := newInitService(t, base, testSchemaRef)
	report, err := service.RefreshRouting(context.Background(), initialize.RefreshRequest{
		Selection: initialize.RootSelection{Explicit: true, Path: root},
	})
	if err != nil || report.HasConflicts() {
		t.Fatalf("inline setup refresh = report %#v err %v", report, err)
	}
	agents := readTestFile(t, filepath.Join(root, testAgentsName))
	if !strings.Contains(agents, testEscapedDescription) {
		t.Fatalf("inline fixture missing expected table row:\n%s", agents)
	}
	return root, service
}

func TestInlineRefreshRefusesEditedInlinePayload(t *testing.T) {
	testCases := []struct {
		name       string
		toFileMode bool
	}{
		{name: "same mode refresh"},
		{name: "inline to file transition", toFileMode: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			base := t.TempDir()
			root, service := setupOwnedInlineHarness(t, base)
			agentsPath := filepath.Join(root, testAgentsName)
			agents := readTestFile(t, agentsPath)
			tampered := strings.Replace(agents, testEscapedDescription, "Tampered inline ownership", 1)
			if tampered == agents {
				t.Fatal("inline fixture edit did not change row")
			}
			writeTestFile(t, agentsPath, tampered)
			if testCase.toFileMode {
				manifestPath := filepath.Join(root, testManifestName)
				manifest := readTestFile(t, manifestPath)
				fileManifest := strings.Replace(manifest, "mode: inline", "mode: file", 1)
				if fileManifest == manifest {
					t.Fatal("mode switch fixture edit did not change manifest")
				}
				writeTestFile(t, manifestPath, fileManifest)
			}
			before := treeSnapshot(t, root)
			report, err := service.RefreshRouting(context.Background(), initialize.RefreshRequest{
				Selection: initialize.RootSelection{Explicit: true, Path: root},
			})
			if err != nil {
				t.Fatalf("RefreshRouting() error = %v", err)
			}
			if !report.HasConflicts() || len(report.Conflicts) != 1 ||
				report.Conflicts[0].Code != testRouterModifiedCode || report.Conflicts[0].Path != testAgentsName {
				t.Fatalf("conflicts = %#v, want edited inline AGENTS ownership conflict", report.Conflicts)
			}
			if len(report.Proposed) != 0 || len(report.Committed) != 0 ||
				len(report.Failed) != 0 || len(report.Remaining) != 0 {
				t.Fatalf("conflict report included actions: %#v", report)
			}
			if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
				t.Fatalf("edited inline refresh changed tree:\nbefore=%#v\nafter=%#v", before, after)
			}
			if testCase.toFileMode {
				if _, statErr := os.Lstat(filepath.Join(root, testRouterName)); !os.IsNotExist(statErr) {
					t.Fatalf("inline-to-file conflict created ROUTER.md: %v", statErr)
				}
			}
		})
	}
}
