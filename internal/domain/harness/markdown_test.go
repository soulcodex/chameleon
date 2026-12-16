package harness_test

import (
	"testing"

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
			if got := harness.CountPhysicalLines([]byte(testCase.data)); got != testCase.want {
				t.Fatalf("CountPhysicalLines(%q) = %d, want %d", testCase.data, got, testCase.want)
			}
		})
	}
}

func TestMarkdownPolicyDefaultNullOverrideAndReenable(t *testing.T) {
	path := harness.RelativePath("rules/a.md")
	other := harness.RelativePath("rules/b.md")

	omitted := harness.MarkdownPolicy{}
	limit, enabled := omitted.LimitFor(path)
	if !enabled || limit != 300 {
		t.Fatalf("omitted policy = (%d, %v), want (300, true)", limit, enabled)
	}

	disabled := harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Null: true},
		Overrides: map[harness.RelativePath]int{path: 50},
	}
	if limit, enabled := disabled.LimitFor(path); enabled || limit != 0 {
		t.Fatalf("null policy = (%d, %v), want disabled", limit, enabled)
	}

	enabledWithOverride := harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Value: 120},
		Overrides: map[harness.RelativePath]int{path: 50},
	}
	if limit, enabled := enabledWithOverride.LimitFor(path); !enabled || limit != 50 {
		t.Fatalf("override policy = (%d, %v), want (50, true)", limit, enabled)
	}
	if limit, enabled := enabledWithOverride.LimitFor(other); !enabled || limit != 120 {
		t.Fatalf("global policy = (%d, %v), want (120, true)", limit, enabled)
	}
}
