package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func rootPlan(file string) change.Plan {
	return change.Plan{
		RootCreate: true,
		Actions: []change.Action{
			{Kind: change.Directory, Path: change.RootPath},
			{Kind: change.Create, Path: file, Data: []byte("DATA")},
		},
	}
}

func TestCommitCreatesRootExclusivelyAndReportsFailures(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, "harness")
	outcome, err := commitForTest(t, root, rootPlan(testFileA))
	if err != nil {
		t.Fatalf("Commit() new root error = %v", err)
	}
	if !reflect.DeepEqual(summaryList(outcome.Committed), []string{testDirectoryRoot, testCreateA}) {
		t.Fatalf(testCommittedFmt, summaryList(outcome.Committed))
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() {
		t.Fatalf("created root = %v err=%v", info, err)
	}
	data, _ := os.ReadFile(filepath.Join(root, testFileA))
	if string(data) != "DATA" {
		t.Fatalf("created file = %q", data)
	}

	missing := filepath.Join(parent, "missing", "harness")
	outcome, err = commitForTest(t, missing, rootPlan(testFileB))
	if err == nil {
		t.Fatal("Commit() created root with missing parent")
	}
	if len(outcome.Committed) != 0 || !reflect.DeepEqual(summaryList(outcome.Failed), []string{testDirectoryRoot}) ||
		!reflect.DeepEqual(summaryList(outcome.Remaining), []string{"create b.txt"}) {
		t.Fatalf("missing parent outcome = %#v", outcome)
	}
	if _, statErr := os.Lstat(missing); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("missing parent path appeared: %v", statErr)
	}

	raced := filepath.Join(parent, "raced")
	if err := os.Mkdir(raced, 0o755); err != nil {
		t.Fatalf("mkdir raced: %v", err)
	}
	outcome, err = commitForTest(t, raced, rootPlan(testFileC))
	if err == nil {
		t.Fatal("Commit() ignored root that appeared before exclusive creation")
	}
	if len(outcome.Committed) != 0 || !reflect.DeepEqual(summaryList(outcome.Failed), []string{testDirectoryRoot}) ||
		!reflect.DeepEqual(summaryList(outcome.Remaining), []string{"create c.txt"}) {
		t.Fatalf("raced root outcome = %#v", outcome)
	}
	if _, statErr := os.Lstat(filepath.Join(raced, testFileC)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("raced root got content: %v", statErr)
	}
}

func TestCommitCreatesPlannedDirectoriesOnly(t *testing.T) {
	root := t.TempDir()
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Directory, Path: testRulesDir},
		{Kind: change.Create, Path: "rules/a.md", Data: []byte("RULE")},
	}}
	outcome, err := commitForTest(t, root, plan)
	if err != nil {
		t.Fatalf("Commit() error = %v", err)
	}
	if !reflect.DeepEqual(summaryList(outcome.Committed), []string{"directory rules", "create rules/a.md"}) {
		t.Fatalf(testCommittedFmt, summaryList(outcome.Committed))
	}
	info, err := os.Lstat(filepath.Join(root, testRulesDir))
	if err != nil || !info.IsDir() {
		t.Fatalf("created directory = %v err=%v", info, err)
	}
	data, _ := os.ReadFile(filepath.Join(root, testRulesDir, "a.md"))
	if string(data) != "RULE" {
		t.Fatalf("file content = %q", data)
	}
}
