package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func TestCommitHonorsRealDirectoryLockAndRelease(t *testing.T) {
	root := t.TempDir()
	before, err := os.Lstat(root)
	if err != nil {
		t.Fatalf("lstat root: %v", err)
	}
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: testFileA, Data: []byte("A")},
	}}
	lockFile := acquireTestDirLock(t, root)
	outcome, commitErr := commitForTest(t, root, plan)
	if commitErr == nil {
		t.Fatal("Commit() succeeded while cooperating writer held directory lock")
	}
	if !errors.Is(commitErr, syscall.EWOULDBLOCK) && !errors.Is(commitErr, syscall.EAGAIN) {
		t.Fatalf("Commit() lock error = %v, want blocking contention error", commitErr)
	}
	if len(outcome.Committed) != 0 || len(outcome.Failed) != 0 ||
		!reflect.DeepEqual(summaryList(outcome.Remaining), []string{testCreateA}) {
		t.Fatalf("outcome = %#v, want all actions remaining", outcome)
	}
	if _, err := os.Lstat(filepath.Join(root, testFileA)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("contended commit wrote target: %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("lock contention created files or dirs: %v entries=%v", err, entries)
	}
	after, err := os.Lstat(root)
	if err != nil {
		t.Fatalf("lstat root after lock refusal: %v", err)
	}
	if after.Mode() != before.Mode() || !after.ModTime().Equal(before.ModTime()) {
		t.Fatalf("lock refusal changed directory metadata: before=%v after=%v", before, after)
	}
	if err := lockFile.Close(); err != nil {
		t.Fatalf("release lock: %v", err)
	}
	outcome, commitErr = commitForTest(t, root, plan)
	if commitErr != nil {
		t.Fatalf("Commit() after lock release error = %v", commitErr)
	}
	if !reflect.DeepEqual(summaryList(outcome.Committed), []string{testCreateA}) {
		t.Fatalf(testCommittedFmt, outcome.Committed)
	}
	data, err := os.ReadFile(filepath.Join(root, testFileA))
	if err != nil || string(data) != "A" {
		t.Fatalf("committed content = %q err=%v", data, err)
	}
}
