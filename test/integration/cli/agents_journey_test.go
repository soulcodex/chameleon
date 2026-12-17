package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testAgentCommand      = "agent"
	testAgentRoles        = "roles"
	testReviewerID        = "reviewer"
	testAgentDraftPath    = "roles/reviewer.md"
	testAgentAlternate    = "roles/team/lead.md"
	testReviewerMember    = "reviewer.md"
	testAlternateMember   = "team/lead.md"
	testAlternateAgentSrc = "---\ntype: Agent\nid: lead\nstatus: stable\ndescription: Lead alternate agent.\n---\nLead body.\n"
)

func TestAgentRestrictedPathPublicCLIJourney(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, "chameleon-test")
	buildCLI(t, binary)
	work := filepath.Join(base, "work")
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatalf("mkdir work: %v", err)
	}
	restricted := filepath.Join(base, "restricted-path")
	if err := os.Mkdir(restricted, 0o755); err != nil {
		t.Fatalf("mkdir restricted path: %v", err)
	}
	root := filepath.Join(work, testHarnessDir)
	code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("init = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	manifestPath := filepath.Join(root, testManifestFile)
	initManifest := readFile(t, manifestPath)
	customManifest := strings.Replace(initManifest, "  agents:\n    folder: agents\n", "  agents:\n    folder: "+testAgentRoles+"\n", 1)
	if customManifest == initManifest {
		t.Fatalf("init manifest did not contain default agents folder:\n%s", initManifest)
	}
	writeFile(t, manifestPath, customManifest)
	agentsPath := filepath.Join(root, "AGENTS.md")
	routerPath := filepath.Join(root, testRouterFile)
	agentsBefore := readFile(t, agentsPath)
	routerBefore := readFile(t, routerPath)

	beforeDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testAdd, testReviewerID, testDryRunFlag, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testDryRunText) ||
		!strings.Contains(stdout, "create "+testAgentDraftPath) || !strings.Contains(stdout, "replace "+testManifestFile) {
		t.Fatalf("dry-run add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertTreeEqual(t, beforeDry, treeSnapshot(t, root), "dry-run agent add changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testAdd, "Bad Role", testRootFlag, testHarnessDir)
	if code != 2 || stdout != "" || !strings.Contains(stderr, "Error:") {
		t.Fatalf("invalid add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertTreeEqual(t, beforeDry, treeSnapshot(t, root), "invalid agent add changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testAdd, testReviewerID, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	draft := readFile(t, filepath.Join(root, testAgentDraftPath))
	if !strings.Contains(draft, "type: Agent") || !strings.Contains(draft, "id: "+testReviewerID) ||
		!strings.Contains(draft, "status: draft") {
		t.Fatalf("draft source = %q", draft)
	}
	manifest := readFile(t, manifestPath)
	if !strings.Contains(manifest, "path: "+testReviewerMember) ||
		strings.Contains(manifest, testAgentRoles+"/"+testReviewerMember) {
		t.Fatalf("manifest membership = %q", manifest)
	}
	if readFile(t, agentsPath) != agentsBefore || readFile(t, routerPath) != routerBefore {
		t.Fatal("agent add changed root routing files")
	}

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Warnings (1)") ||
		!strings.Contains(stdout, "[agent.draft]") || !strings.Contains(stdout, testAgentDraftPath) ||
		!strings.Contains(stdout, testErrorsZero) {
		t.Fatalf("check after add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}

	writeFile(t, filepath.Join(root, testAgentAlternate), testAlternateAgentSrc)
	beforeSyncDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testSyncCommand, testDryRunFlag, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testDryRunText) ||
		!strings.Contains(stdout, "replace "+testManifestFile) {
		t.Fatalf("dry-run sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertTreeEqual(t, beforeSyncDry, treeSnapshot(t, root), "dry-run agent sync changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testSyncCommand, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(readFile(t, manifestPath), "path: "+testAlternateMember) {
		t.Fatalf("sync manifest missing alternate membership:\n%s", readFile(t, manifestPath))
	}
	if readFile(t, filepath.Join(root, testAgentAlternate)) != testAlternateAgentSrc {
		t.Fatal("sync changed alternate agent source bytes")
	}
	if readFile(t, agentsPath) != agentsBefore || readFile(t, routerPath) != routerBefore {
		t.Fatal("agent sync changed root routing files")
	}

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testDelete, testReviewerID, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("delete = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if _, err := os.Lstat(filepath.Join(root, testAgentDraftPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("delete kept agent source: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, testAgentRoles)); err != nil {
		t.Fatalf("delete removed container directory: %v", err)
	}
	if strings.Contains(readFile(t, manifestPath), testReviewerMember) ||
		!strings.Contains(readFile(t, manifestPath), testAlternateMember) {
		t.Fatalf("manifest after delete:\n%s", readFile(t, manifestPath))
	}
	if readFile(t, agentsPath) != agentsBefore || readFile(t, routerPath) != routerBefore {
		t.Fatal("agent delete changed root routing files")
	}
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testErrorsZero) ||
		!strings.Contains(stdout, testWarningsZero) {
		t.Fatalf("final check = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
}
