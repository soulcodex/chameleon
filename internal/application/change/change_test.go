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
	testConflictCode         = "code"
	testConflictMessage      = "message"
	testConflictAlphaCode    = "alpha-code"
	testConflictZetCode      = "zeta-code"
	testConflictAlphaMessage = "alpha-message"
	testConflictZetaMessage  = "zeta-message"
	testConflictAPath        = "a.md"
	testConflictBPath        = "b.md"
	testConflictCPath        = "c.md"
)

func TestSortConflictsStableExactOrdering(t *testing.T) {
	firstTie := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 1, Column: 1}, testConflictMessage, "first-tie")
	secondTie := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 1, Column: 1}, testConflictMessage, "second-tie")
	line := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 2, Column: 1}, testConflictMessage, "line")
	column := diagnostic.NewError(testConflictCode, testConflictAPath, diagnostic.Position{Line: 1, Column: 2}, testConflictMessage, "column")
	codePriority := diagnostic.NewError(testConflictAlphaCode, testConflictBPath, diagnostic.Position{Line: 9, Column: 9}, testConflictMessage, "code-priority")
	codeLaterPosition := diagnostic.NewError(testConflictZetCode, testConflictBPath, diagnostic.Position{Line: 1, Column: 1}, testConflictMessage, "code-later-position")
	messageEarly := diagnostic.NewError(testConflictCode, testConflictCPath, diagnostic.Position{Line: 1, Column: 1}, testConflictAlphaMessage, "message-early")
	messageLate := diagnostic.NewError(testConflictCode, testConflictCPath, diagnostic.Position{Line: 1, Column: 1}, testConflictZetaMessage, "message-late")
	input := []diagnostic.Diagnostic{
		messageLate, firstTie, codeLaterPosition, column, messageEarly, codePriority, line, secondTie,
	}
	original := append([]diagnostic.Diagnostic(nil), input...)

	ordered := change.SortConflicts(input)
	assert.Equal(t, original, input, "SortConflicts must clone without mutating input")
	wantOrder := []string{
		firstTie.Fix, secondTie.Fix, column.Fix, line.Fix,
		codePriority.Fix, codeLaterPosition.Fix, messageEarly.Fix, messageLate.Fix,
	}
	gotOrder := make([]string, 0, len(ordered))
	for _, finding := range ordered {
		gotOrder = append(gotOrder, finding.Fix)
	}
	assert.Equal(t, wantOrder, gotOrder)
}
