package harness_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestCountPhysicalLines(t *testing.T) {
	testCases := []struct {
		name string
		data string
		want int
	}{
		{name: "empty", data: "", want: 0},
		{name: "unterminated single line", data: "alpha", want: 1},
		{name: "final newline no phantom", data: "alpha\n", want: 1},
		{name: "blank physical lines count", data: "alpha\n\nbeta\n", want: 3},
		{name: "unterminated final line counts", data: "alpha\nbeta", want: 2},
		{name: "crlf is one terminator", data: "alpha\r\nbeta\r\n", want: 1 + 1},
		{name: "mixed crlf and lf", data: "alpha\r\nbeta\ngamma\r\n", want: 3},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.want, harness.CountPhysicalLines([]byte(testCase.data)))
		})
	}
}

func TestMarkdownPolicyDefaultNullOverrideAndReenable(t *testing.T) {
	path := harness.RelativePath("rules/a.md")
	other := harness.RelativePath("rules/b.md")

	omitted := harness.MarkdownPolicy{}
	limit, enabled := omitted.LimitFor(path)
	assert.True(t, enabled)
	assert.Equal(t, 300, limit)

	disabled := harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Null: true},
		Overrides: map[harness.RelativePath]int{path: 50},
	}
	limit, enabled = disabled.LimitFor(path)
	assert.False(t, enabled)
	assert.Zero(t, limit)

	enabledWithOverride := harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Value: 120},
		Overrides: map[harness.RelativePath]int{path: 50},
	}
	limit, enabled = enabledWithOverride.LimitFor(path)
	assert.True(t, enabled)
	assert.Equal(t, 50, limit)
	limit, enabled = enabledWithOverride.LimitFor(other)
	assert.True(t, enabled)
	assert.Equal(t, 120, limit)
}
