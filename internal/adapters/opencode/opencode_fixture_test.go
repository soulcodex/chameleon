package opencode_test

import "github.com/soulcodex/chameleon/internal/domain/harness"

func testPolicy() harness.MarkdownPolicy {
	return harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Value: harness.DefaultMarkdownMaxLines},
		Overrides: map[harness.RelativePath]int{},
	}
}
