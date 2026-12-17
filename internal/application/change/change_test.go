package change_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func TestSortActionsStableByPath(t *testing.T) {
	actions := []change.Action{
		change.CreateAction("b", []byte("first-b")),
		change.CreateAction("a", []byte("only-a")),
		change.CreateAction("b", []byte("second-b")),
	}
	change.SortActions(actions)
	assert.Equal(t, []string{"a", "b", "b"}, []string{actions[0].Path, actions[1].Path, actions[2].Path})
	assert.Equal(t, "only-a", string(actions[0].Data))
	assert.Equal(t, "first-b", string(actions[1].Data))
	assert.Equal(t, "second-b", string(actions[2].Data))
}

const (
	testConflictCode    = "code"
	testConflictMessage = "message"
	testConflictAPath   = "a.md"
	testConflictBPath   = "b.md"
)

func TestSortConflictsStableExactOrdering(t *testing.T) {
	first := diagnostic.NewError(testConflictCode, testConflictBPath, diagnostic.Position{Line: 1, Column: 1}, testConflictMessage, "first-fix")
	second := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 1, Column: 1}, testConflictMessage, "second-fix")
	third := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 1, Column: 1}, testConflictMessage, "third-fix")
	line := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 2, Column: 1}, testConflictMessage, "line-fix")
	column := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 1, Column: 2}, testConflictMessage, "column-fix")
	input := []diagnostic.Diagnostic{first, second, third, line, column}
	original := append([]diagnostic.Diagnostic(nil), input...)

	ordered := change.SortConflicts(input)
	assert.Equal(t, original, input, "SortConflicts must clone without mutating input")
	assert.Equal(t, []string{second.Fix, third.Fix, column.Fix, line.Fix, first.Fix}, []string{
		ordered[0].Fix, ordered[1].Fix, ordered[2].Fix, ordered[3].Fix, ordered[4].Fix,
	})
}
