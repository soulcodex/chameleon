package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func TestCommitStopsOnLaterWriteFailureWithPartialReport(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires non-root permission denial for later-write failure")
	}
	root := t.TempDir()
	writeHarnessFile(t, root, testFirstFile, "OLD")
	if err := os.Chmod(filepath.Join(root, testFirstFile), 0o640); err != nil {
		t.Fatalf("chmod first.txt: %v", err)
	}
	lockedDir := filepath.Join(root, "locked")
	if err := os.Mkdir(lockedDir, 0o755); err != nil {
		t.Fatalf("mkdir locked: %v", err)
	}
	if err := os.Chmod(lockedDir, 0o555); err != nil {
		t.Fatalf("chmod locked: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(lockedDir, 0o755) })
	expectedFirst := existingSnapshot(t, root, testFirstFile)
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Replace, Path: testFirstFile, Data: []byte("NEW"), Expected: expectedFirst},
		{Kind: change.Create, Path: "locked/fail.txt", Data: []byte("FAIL")},
		{Kind: change.Create, Path: "last.txt", Data: []byte("LAST")},
	}}
	outcome, err := commitForTest(t, root, plan)
	if err == nil {
		t.Fatal("Commit() succeeded despite later write failure")
	}
	if !reflect.DeepEqual(summaryList(outcome.Committed), []string{"replace first.txt"}) ||
		!reflect.DeepEqual(summaryList(outcome.Failed), []string{"create locked/fail.txt"}) ||
		!reflect.DeepEqual(summaryList(outcome.Remaining), []string{"create last.txt"}) {
		t.Fatalf(testOutcomeFmt, outcome)
	}
	firstData, _ := os.ReadFile(filepath.Join(root, testFirstFile))
	firstInfo, _ := os.Lstat(filepath.Join(root, testFirstFile))
	if string(firstData) != "NEW" || firstInfo.Mode().Perm() != 0o640 {
		t.Fatalf("committed replacement restored stale preimage: content=%q mode=%o", firstData, firstInfo.Mode().Perm())
	}
	if _, err := os.Lstat(filepath.Join(root, "locked", "fail.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed action created target: %v", err)
	}
	if _, err := os.Lstat(filepath.Join(root, "last.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("remaining action ran after failure: %v", err)
	}
	if entries, err := os.ReadDir(lockedDir); err != nil || len(entries) != 0 {
		t.Fatalf("failed action left scratch or files: err=%v entries=%v", err, entries)
	}
}
