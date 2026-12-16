package filesystem_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	"github.com/soulcodex/chameleon/internal/application/change"
)

func newMutationAdapter() *filesystem.Mutator {
	return filesystem.NewMutator("", nil)
}

func existingSnapshot(t *testing.T, root, rel string) change.Snapshot {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("lstat %s: %v", rel, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return change.Snapshot{
		Exists:  true,
		Regular: info.Mode().IsRegular(),
		Mode:    info.Mode().Perm(),
		Data:    data,
	}
}

func acquireTestDirLock(t *testing.T, root string) *os.File {
	t.Helper()
	file, err := os.Open(root)
	if err != nil {
		t.Fatalf("open lock fixture: %v", err)
	}
	conn, err := file.SyscallConn()
	if err != nil {
		_ = file.Close()
		t.Fatalf("SyscallConn: %v", err)
	}
	var lockErr error
	if err := conn.Control(func(fd uintptr) {
		lockErr = unix.Flock(int(fd), unix.LOCK_EX|unix.LOCK_NB)
	}); err != nil {
		_ = file.Close()
		t.Fatalf("Control: %v", err)
	}
	if lockErr != nil {
		_ = file.Close()
		t.Fatalf("Flock: %v", lockErr)
	}
	return file
}

func commitForTest(t *testing.T, root string, plan change.Plan) (change.Outcome, error) {
	t.Helper()
	return newMutationAdapter().Commit(context.Background(), root, plan)
}

func summaryList(summaries []change.Summary) []string {
	result := make([]string, 0, len(summaries))
	for _, summary := range summaries {
		result = append(result, string(summary.Kind)+" "+summary.Path)
	}
	return result
}
