package di

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
)

func TestInitDryRunCreatesNothingForAbsentAndExistingRoots(t *testing.T) {
	base := t.TempDir()
	info := configuredInfo(testSchemaRef)
	code, stdout, stderr := runIn(t, base, info, testInitCommand, "new-harness", testDryRunFlag, testFormatFlag, testJSONName)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("absent dry-run = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "\"dry_run\": true") || !strings.Contains(stdout, "\"kind\": \"directory\"") {
		t.Fatalf("absent dry-run report = %q", stdout)
	}
	if _, err := os.Lstat(filepath.Join(base, "new-harness")); !os.IsNotExist(err) {
		t.Fatalf("dry-run created absent root: %v", err)
	}
	if entries := treePaths(base); len(entries) != 0 {
		t.Fatalf("dry-run created parent entries: %v", entries)
	}
	root := filepath.Join(base, testExistingDir)
	writeTestFile(t, filepath.Join(root, testKeepFile), "KEEP")
	writeTestFile(t, filepath.Join(root, testAgentsName), "# Existing\n")
	before := treeSnapshot(t, root)
	code, stdout, stderr = runIn(t, base, info, testInitCommand, testExistingDir, testDryRunFlag)
	if code != cobracli.ExitSuccess || stderr != "" || !strings.Contains(stdout, "Dry run: true") {
		t.Fatalf("existing dry-run = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if strings.Contains(stdout, "directory .") {
		t.Fatalf("existing root dry-run proposed root creation:\n%s", stdout)
	}
	if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("dry-run changed existing tree:\nbefore=%#v\nafter=%#v", before, after)
	}
}

func TestInitRefusesConflictsWithoutChangingTree(t *testing.T) {
	info := configuredInfo(testSchemaRef)
	testCases := []struct {
		name     string
		setup    func(t *testing.T, root string)
		wantCode string
		wantPath string
	}{
		{
			name: "existing manifest",
			setup: func(t *testing.T, root string) {
				writeTestFile(t, filepath.Join(root, testManifestName), testManifestAPI)
			},
			wantCode: "init.manifest_exists",
			wantPath: "chameleon.yaml",
		},
		{
			name: "existing lock",
			setup: func(t *testing.T, root string) {
				writeTestFile(t, filepath.Join(root, testLockName), "{\"schema_version\":1,\"entries\":[]}\n")
			},
			wantCode: "init.lock_exists",
			wantPath: "chameleon.skills.lock.json",
		},
		{
			name: "malformed markers",
			setup: func(t *testing.T, root string) {
				writeTestFile(t, filepath.Join(root, testAgentsName),
					"USER_SENTINEL\n<!-- chameleon:router:start -->\n<!-- chameleon:router:start -->\n")
			},
			wantCode: "init.markers_malformed",
			wantPath: "AGENTS.md",
		},
		{
			name: "unmanaged router",
			setup: func(t *testing.T, root string) {
				writeTestFile(t, filepath.Join(root, testAgentsName), "USER_SENTINEL\n")
				writeTestFile(t, filepath.Join(root, testRouterName), "# Hand written\n")
			},
			wantCode: "init.router_unmanaged",
			wantPath: "ROUTER.md",
		},
		{
			name: "over budget proposed agents",
			setup: func(t *testing.T, root string) {
				writeTestFile(t, filepath.Join(root, testAgentsName), strings.Repeat(testOutsideLine, 305))
			},
			wantCode: "markdown.over_line_limit",
			wantPath: "AGENTS.md",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, testHarnessDir)
			if err := os.Mkdir(root, 0o755); err != nil {
				t.Fatalf("mkdir root: %v", err)
			}
			testCase.setup(t, root)
			before := treeSnapshot(t, root)
			code, stdout, stderr := runIn(t, base, info, testInitCommand, testHarnessDir)
			if code != cobracli.ExitFindings || stderr != "" {
				t.Fatalf("conflict = exit %d stdout %q stderr %q", code, stdout, stderr)
			}
			want := "[" + testCase.wantCode + "] " + testCase.wantPath
			if !strings.Contains(stdout, want) || !strings.Contains(stdout, "Committed (0):") {
				t.Fatalf("conflict report missing %q:\n%s", want, stdout)
			}
			if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
				t.Fatalf("conflict changed tree:\nbefore=%#v\nafter=%#v", before, after)
			}
		})
	}
}

func TestInitRefusesFinalSymlinkTargets(t *testing.T) {
	info := configuredInfo(testSchemaRef)
	for _, targetName := range []string{testAgentsName, testRouterName, testIgnoreName} {
		t.Run(targetName, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, testHarnessDir)
			if err := os.Mkdir(root, 0o755); err != nil {
				t.Fatalf("mkdir root: %v", err)
			}
			writeTestFile(t, filepath.Join(base, testOutsideSentinel), "OUTSIDE_SENTINEL")
			if err := os.Symlink(filepath.Join("..", testOutsideSentinel), filepath.Join(root, targetName)); err != nil {
				t.Fatalf("symlink: %v", err)
			}
			before := treeSnapshot(t, root)
			code, stdout, stderr := runIn(t, base, info, testInitCommand, testHarnessDir)
			if code != cobracli.ExitFindings || stderr != "" {
				t.Fatalf("symlink target = exit %d stdout %q stderr %q", code, stdout, stderr)
			}
			want := "[init.target_not_regular] " + targetName
			if !strings.Contains(stdout, want) {
				t.Fatalf("conflict report missing %q:\n%s", want, stdout)
			}
			if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
				t.Fatalf("symlink conflict changed tree:\nbefore=%#v\nafter=%#v", before, after)
			}
			if got := readTestFile(t, filepath.Join(base, testOutsideSentinel)); got != "OUTSIDE_SENTINEL" {
				t.Fatalf("outside sentinel changed = %q", got)
			}
		})
	}
}
