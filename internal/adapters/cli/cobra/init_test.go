package cobra_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

type scriptedInitializer struct {
	request initialize.Request
	report  change.Report
	err     error
	calls   int
}

func (s *scriptedInitializer) Init(_ context.Context, request initialize.Request) (change.Report, error) {
	s.calls++
	s.request = request
	return s.report, s.err
}

func newInitCLI(initializer cobracli.Initializer, stdout, stderr *bytes.Buffer) *cobracli.CLI {
	return cobracli.New(testIdentity(), newChecker(), initializer, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, noopScopes{}, noopSkillProfiles{}, noopSkills{}, noopSync{}, noopApply{}, output.New(stdout), nil, stdout, stderr)
}

func runInitCLI(t *testing.T, initializer *scriptedInitializer, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := newInitCLI(initializer, &stdout, &stderr).Run(context.Background(), args)
	return code, stdout.String(), stderr.String()
}

func TestInitMapsPositionalFlagsAndJSON(t *testing.T) {
	initializer := &scriptedInitializer{report: change.Report{
		DryRun:   true,
		Proposed: []change.Summary{{Kind: change.Create, Path: testManifestFileName}},
	}}
	code, stdout, stderr := runInitCLI(t, initializer,
		testInitCommand, "harness", "--omit-router-file", "--dry-run", testFormatFlag, testJSONFormat)
	require.Equal(t, 0, code)
	require.Empty(t, stderr)
	assert.Equal(t, 1, initializer.calls)
	assert.Equal(t, "harness", initializer.request.Selection.Positional)
	assert.False(t, initializer.request.Selection.Explicit)
	assert.True(t, initializer.request.OmitRouterFile)
	assert.True(t, initializer.request.DryRun)
	var parsed map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &parsed), "init json invalid output=%q", stdout)
	for _, key := range []string{"dry_run", "conflicts", "proposed", "committed", "failed", "remaining"} {
		_, ok := parsed[key]
		assert.True(t, ok, "init json missing key %q: %#v", key, parsed)
	}
	assert.Equal(t, true, parsed["dry_run"])
	proposed := parsed["proposed"].([]any)
	first := proposed[0].(map[string]any)
	assert.Equal(t, "create", first["kind"])
	assert.Equal(t, testManifestFileName, first["path"])

	rootInitializer := &scriptedInitializer{report: change.Report{Proposed: []change.Summary{}}}
	code, stdout, stderr = runInitCLI(t, rootInitializer, testRootFlag, testCustomRoot, testInitCommand)
	require.Equal(t, 0, code)
	require.NotEmpty(t, stdout)
	require.Empty(t, stderr)
	assert.True(t, rootInitializer.request.Selection.Explicit)
	assert.Equal(t, testCustomRoot, rootInitializer.request.Selection.Path)
	assert.Empty(t, rootInitializer.request.Selection.Positional)
}

func TestInitInvocationAndSchemaErrors(t *testing.T) {
	invalidFormat := &scriptedInitializer{}
	code, stdout, stderr := runInitCLI(t, invalidFormat, testInitCommand, testFormatFlag, "yaml")
	require.Equal(t, 2, code)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "format must be text or json")
	assert.Zero(t, invalidFormat.calls)
	tooMany := &scriptedInitializer{}
	code, stdout, stderr = runInitCLI(t, tooMany, testInitCommand, "one", "two")
	require.Equal(t, 2, code)
	assert.Empty(t, stdout)
	assert.NotEmpty(t, stderr)
	assert.Zero(t, tooMany.calls)
	ambiguous := &scriptedInitializer{err: initialize.ErrAmbiguousRoot}
	code, stdout, stderr = runInitCLI(t, ambiguous, testRootFlag, testCustomRoot, testInitCommand, "target")
	require.Equal(t, 2, code)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "positional path and --root")
	assert.True(t, ambiguous.request.Selection.Explicit)
	assert.Equal(t, testCustomRoot, ambiguous.request.Selection.Path)
	assert.Equal(t, "target", ambiguous.request.Selection.Positional)
	schemaFailure := &scriptedInitializer{err: errors.New("schema identity is not configured")}
	code, stdout, stderr = runInitCLI(t, schemaFailure, testInitCommand)
	require.Equal(t, 2, code)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "Error: schema identity is not configured")
}

func TestInitConflictRendersReportAndExitFindings(t *testing.T) {
	initializer := &scriptedInitializer{report: change.Report{
		DryRun: true,
		Conflicts: []diagnostic.Diagnostic{diagnostic.NewError(
			"init.manifest_exists", testManifestFileName, diagnostic.Position{},
			"Existing manifest conflicts with init.", "Remove the manifest explicitly.",
		)},
	}}
	code, stdout, stderr := runInitCLI(t, initializer, testInitCommand)
	require.Equal(t, 1, code)
	require.Empty(t, stderr)
	for _, want := range []string{"Conflicts (1):", "[init.manifest_exists] chameleon.yaml", "Proposed (0):", "Fix:"} {
		assert.Contains(t, stdout, want)
	}
}

func TestInitPartialCommitRendersBeforeError(t *testing.T) {
	initializer := &scriptedInitializer{
		report: change.Report{
			Proposed: []change.Summary{
				{Kind: change.Create, Path: "a.txt"}, {Kind: change.Create, Path: "b.txt"},
			},
			Committed: []change.Summary{{Kind: change.Create, Path: "a.txt"}},
			Failed:    []change.Summary{{Kind: change.Create, Path: "b.txt"}},
			Remaining: []change.Summary{},
		},
		err: errors.New("partial commit failed"),
	}
	code, stdout, stderr := runInitCLI(t, initializer, testInitCommand)
	require.Equal(t, 2, code)
	for _, want := range []string{"Proposed (2):", "Committed (1):", "Failed (1):", "create b.txt", "Remaining (0):"} {
		assert.Contains(t, stdout, want)
	}
	assert.Contains(t, stderr, "Error: partial commit failed")
	var outputBuffer, errorBuffer bytes.Buffer
	cli := cobracli.New(testIdentity(), newChecker(), &scriptedInitializer{report: initializer.report}, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, noopScopes{}, noopSkillProfiles{}, noopSkills{}, noopSync{}, noopApply{},
		output.New(failingWriter{}), nil, &outputBuffer, &errorBuffer)
	code = cli.Run(context.Background(), []string{testInitCommand})
	require.Equal(t, 2, code)
	assert.Contains(t, errorBuffer.String(), testOutputUnavailable)
}

func TestInitHelpShowsLocalFlags(t *testing.T) {
	initializer := &scriptedInitializer{}
	code, stdout, stderr := runInitCLI(t, initializer, testInitCommand, testHelpFlag)
	require.Equal(t, 0, code)
	require.Empty(t, stderr)
	for _, want := range []string{"init [path]", "--omit-router-file", "--dry-run", testFormatFlag} {
		assert.Contains(t, stdout, want)
	}
	assert.Zero(t, initializer.calls)
}
