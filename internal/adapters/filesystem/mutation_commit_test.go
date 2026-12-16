package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func TestCommitReplacesPreservingModeCreatesAndRemoves(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testKeepFile, "OLD")
	if err := os.Chmod(filepath.Join(root, testKeepFile), 0o640); err != nil {
		t.Fatalf("chmod keep.txt: %v", err)
	}
	writeHarnessFile(t, root, testRemoveFile, "OWNED")
	keepSnapshot := existingSnapshot(t, root, testKeepFile)
	removeSnapshot := existingSnapshot(t, root, testRemoveFile)
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Replace, Path: testKeepFile, Data: []byte(testNewContent), Expected: keepSnapshot},
		{Kind: change.Create, Path: "created.txt", Data: []byte("NEW FILE")},
		{Kind: change.Remove, Path: testRemoveFile, Expected: removeSnapshot},
	}}
	previousMask := syscall.Umask(0o077)
	outcome, err := commitForTest(t, root, plan)
	syscall.Umask(previousMask)
	if err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	if !reflect.DeepEqual(summaryList(outcome.Committed), []string{
		"replace keep.txt", "create created.txt", "remove remove.txt",
	}) {
		t.Fatalf(testCommittedFmt, summaryList(outcome.Committed))
	}
	if len(outcome.Failed) != 0 || len(outcome.Remaining) != 0 {
		t.Fatalf("outcome = %#v, want complete success", outcome)
	}
	keepInfo, err := os.Lstat(filepath.Join(root, testKeepFile))
	if err != nil {
		t.Fatalf("lstat keep.txt: %v", err)
	}
	keepData, _ := os.ReadFile(filepath.Join(root, testKeepFile))
	if string(keepData) != testNewContent || keepInfo.Mode().Perm() != 0o640 {
		t.Fatalf("replaced file content=%q mode=%o, want NEW and 640", keepData, keepInfo.Mode().Perm())
	}
	createdInfo, err := os.Lstat(filepath.Join(root, "created.txt"))
	if err != nil {
		t.Fatalf("lstat created.txt: %v", err)
	}
	if createdInfo.Mode().Perm() != 0o644 {
		t.Fatalf("created mode = %o, want 644 despite umask", createdInfo.Mode().Perm())
	}
	if _, err := os.Lstat(filepath.Join(root, testRemoveFile)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("owned file still exists: %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("readdir: %v", err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".chameleon-tmp-") {
			t.Fatalf("scratch file left after commit: %s", entry.Name())
		}
	}
}

func TestCommitRefusesSnapshotDriftBeforeContentWrites(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testFileB, "ORIGINAL")
	expectedB := existingSnapshot(t, root, testFileB)
	writeHarnessFile(t, root, testFileB, "DRIFTED")
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: testFileA, Data: []byte("A")},
		{Kind: change.Replace, Path: testFileB, Data: []byte("REPLACEMENT"), Expected: expectedB},
		{Kind: change.Create, Path: testFileC, Data: []byte("C")},
	}}
	outcome, err := commitForTest(t, root, plan)
	if err == nil {
		t.Fatal("Commit() succeeded despite drifted target")
	}
	if len(outcome.Committed) != 0 || !reflect.DeepEqual(summaryList(outcome.Failed), []string{"replace b.txt"}) ||
		!reflect.DeepEqual(summaryList(outcome.Remaining), []string{testCreateA, "create c.txt"}) {
		t.Fatalf(testOutcomeFmt, outcome)
	}
	if _, err := os.Lstat(filepath.Join(root, testFileA)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("drift still wrote earlier action: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, testFileC)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("drift still wrote later action: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(root, testFileB))
	if string(data) != "DRIFTED" {
		t.Fatalf("drift overwrote current bytes: %q", data)
	}
}

func TestCommitRefusesFinalSymlinkMutationTarget(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testOutsideFile, "OUTSIDE_SENTINEL")
	if err := os.Symlink(testOutsideFile, filepath.Join(root, testLinkFile)); err != nil {
		t.Fatalf("create symlink: %v", err)
	}
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: testLinkFile, Data: []byte("OVERWRITE")},
	}}
	outcome, err := commitForTest(t, root, plan)
	if err == nil {
		t.Fatal("Commit() overwrote final symlink target")
	}
	if !reflect.DeepEqual(summaryList(outcome.Failed), []string{"create link.txt"}) {
		t.Fatalf(testOutcomeFmt, outcome)
	}
	info, err := os.Lstat(filepath.Join(root, testLinkFile))
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("final symlink changed: info=%v err=%v", info, err)
	}
	data, _ := os.ReadFile(filepath.Join(root, testOutsideFile))
	if string(data) != "OUTSIDE_SENTINEL" {
		t.Fatalf("symlink target content changed: %q", data)
	}
}
