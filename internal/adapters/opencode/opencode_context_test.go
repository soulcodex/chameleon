package opencode_test

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/opencode"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testManagedStart     = "<!-- chameleon:router:start -->"
	testManagedEnd       = "<!-- chameleon:router:end -->"
	testManagedIntro     = "Read [ROUTER.md](ROUTER.md) from the harness root and load only guidance that applies to the current task."
	testManagedDigest    = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testNativeRootPrefix = "Native copied harness root: "
	testAgentsFileName   = "AGENTS.md"
	testHarnessFolder    = "harness"
	testChameleonFolder  = "chameleon"
	testToolsFolder      = "tools"
	testBearerPrefix     = "Bearer "
	testAuthorizationKey = "Authorization"
)

func testCanonicalAgentsDocument() []byte {
	return []byte(testAgentsPrefix +
		testManagedStart + "\n" +
		testManagedIntro + "\n" +
		"<!-- chameleon:router:mode: file -->\n" +
		"<!-- chameleon:router:digest: " + testManagedDigest + " -->\n" +
		testManagedEnd + "\n" +
		testAgentsSuffix)
}

func TestRendererBindsNativeHarnessRootAfterManagedMarker(t *testing.T) {
	original := testCanonicalAgentsDocument()
	for _, mode := range []harness.RouterMode{harness.RouterFile, harness.RouterInline} {
		t.Run(string(mode), func(t *testing.T) {
			input := validRenderInput(t)
			input.AgentsDocument = append([]byte(nil), original...)
			input.RouterMode = mode
			if mode == harness.RouterInline {
				input.RouterDocument = nil
			}
			files := renderFiles(t, input)
			assert.Equal(t, original, input.AgentsDocument, "renderer changed canonical AGENTS")
			nativeFile, ok := files["chameleon/harness/"+testAgentsFileName]
			require.True(t, ok, "missing native AGENTS")
			expectedRoot := filepath.ToSlash(filepath.Join(input.OutputRoot, testChameleonFolder, testHarnessFolder))
			native := string(nativeFile.Data)
			assert.NotEqual(t, string(original), native)
			assert.Contains(t, native, testNativeRootPrefix+"`"+expectedRoot+"`")
			start := strings.Index(native, testManagedStart)
			end := strings.Index(native, testManagedEnd)
			require.GreaterOrEqual(t, start, 0)
			require.Greater(t, end, start)
			canonicalStart := bytes.Index(original, []byte(testManagedStart))
			canonicalEnd := bytes.Index(original, []byte(testManagedEnd))
			assert.Equal(t, string(original[:canonicalStart]), native[:start])
			assert.Equal(t, string(original[canonicalEnd:]), native[end:])
			assert.Contains(t, native[start:end], expectedRoot)
			assert.NotContains(t, string(original), expectedRoot)
			if mode == harness.RouterInline {
				assert.NotContains(t, files, "chameleon/harness/ROUTER.md")
			} else {
				assert.Equal(t, input.RouterDocument, files["chameleon/harness/ROUTER.md"].Data)
			}
		})
	}
}

func TestRendererNativeAgentsBudgetIncludesRootContext(t *testing.T) {
	input := validRenderInput(t)
	input.Rules = nil
	input.Skills = nil
	input.Agents = nil
	input.RouterMode = harness.RouterInline
	input.RouterDocument = nil
	original := append([]byte(nil), input.AgentsDocument...)
	canonicalLines := harness.CountPhysicalLines(input.AgentsDocument)
	input.Manifest.Markdown = harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Value: canonicalLines},
		Overrides: map[harness.RelativePath]int{},
	}

	result, err := opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	assert.Nil(t, result.Files)
	assert.True(t, hasCode(result.Findings, codeBudget), testFindingsFormat, result.Findings)
	for _, finding := range result.Findings {
		if finding.Code == codeBudget {
			assert.Equal(t, testAgentsFileName, finding.Path)
		}
	}
	assert.Equal(t, original, input.AgentsDocument)

	input.Manifest.Markdown.Overrides[testAgentsFileName] = canonicalLines + 1
	result, err = opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	require.Empty(t, diagnostic.Errors(result.Findings))
	require.NotEmpty(t, result.Files)
	var native []byte
	for _, file := range result.Files {
		if file.Path == "chameleon/harness/"+testAgentsFileName {
			native = file.Data
		}
	}
	require.NotNil(t, native)
	assert.Equal(t, canonicalLines+1, harness.CountPhysicalLines(native))
	assert.Equal(t, original, input.AgentsDocument)

	input.Manifest.Markdown = harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Null: true},
		Overrides: map[harness.RelativePath]int{},
	}
	result, err = opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	require.Empty(t, diagnostic.Errors(result.Findings))
	assert.NotEmpty(t, result.Files)
	assert.Equal(t, original, input.AgentsDocument)
}
