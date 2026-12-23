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
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

type recordingSource struct {
	snapshot check.Snapshot
	err      error
	request  check.Request
}

func (s *recordingSource) Load(_ context.Context, request check.Request) (check.Snapshot, error) {
	s.request = request
	return s.snapshot, s.err
}

func newCheckCLI(source check.Source, stdout, stderr *bytes.Buffer) *cobracli.CLI {
	return cobracli.New(testIdentity(), check.New(source, noEnvPresence{}, noopInspector{}), noopInitializer{}, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, noopScopes{}, noopSkillProfiles{}, noopSkills{}, noopSync{}, noopApply{}, output.New(stdout), nil, stdout, stderr)
}

func runArgs(t *testing.T, source check.Source, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := newCheckCLI(source, &stdout, &stderr).Run(context.Background(), args)
	return code, stdout.String(), stderr.String()
}

func mixedFindingSnapshot() check.Snapshot {
	return check.Snapshot{Findings: []diagnostic.Diagnostic{
		diagnostic.NewWarning("okf.status_unknown", "rules/b.md", diagnostic.Position{Line: 2, Column: 1},
			"Concept uses an unknown OKF 0.3 status and is not active content.", "Use a documented status."),
		diagnostic.NewError("rule.profile_type", "rules/a.md", diagnostic.Position{Line: 1, Column: 1},
			"Declared rule source must be an OKF Guidance concept.", "Add type Guidance."),
	}}
}

func TestCheckAndDoctorShareFindingsAcrossFormats(t *testing.T) {
	code, stdout, stderr := runArgs(t, &recordingSource{snapshot: mixedFindingSnapshot()}, testCheckCommand, testFormatFlag, testJSONFormat)
	require.Equal(t, 1, code)
	require.Empty(t, stderr)
	var parsed map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &parsed), "check json output invalid: %q", stdout)
	errorsList := parsed["errors"].([]any)
	warningsList := parsed["warnings"].([]any)
	require.Len(t, errorsList, 1)
	require.Len(t, warningsList, 1)
	firstError := errorsList[0].(map[string]any)
	for _, key := range []string{"code", "severity", "path", "location", "message", "fix"} {
		_, ok := firstError[key]
		assert.True(t, ok, "diagnostic missing snake_case key %q: %#v", key, firstError)
	}
	assert.Equal(t, "rule.profile_type", firstError["code"])
	assert.Equal(t, "error", firstError["severity"])
	assert.Equal(t, "rules/a.md", firstError["path"])
	assert.Equal(t, "line 1, column 1", firstError["location"])
	firstWarning := warningsList[0].(map[string]any)
	assert.Equal(t, "okf.status_unknown", firstWarning["code"])
	assert.Equal(t, "warning", firstWarning["severity"])

	code, stdout, stderr = runArgs(t, &recordingSource{snapshot: mixedFindingSnapshot()}, testDoctorCommand, testFormatFlag, testTextFormat)
	require.Equal(t, 1, code)
	require.Empty(t, stderr)
	for _, want := range []string{"Errors (1):", "Warnings (1):", "[rule.profile_type]", "[okf.status_unknown]", "Fix:"} {
		assert.Contains(t, stdout, want)
	}
}

func TestCheckAndDoctorExitZeroForWarningsOnly(t *testing.T) {
	snapshot := check.Snapshot{Findings: []diagnostic.Diagnostic{
		diagnostic.NewWarning("rule.draft", "rules/draft.md", diagnostic.Position{},
			"Concept is a draft and is not active content.", "Review the draft."),
	}}
	for _, args := range [][]string{
		{testCheckCommand, testFormatFlag, testJSONFormat},
		{testDoctorCommand, testFormatFlag, testJSONFormat},
	} {
		code, stdout, stderr := runArgs(t, &recordingSource{snapshot: snapshot}, args...)
		require.Equal(t, 0, code, "%v stderr %q", args, stderr)
		require.Empty(t, stderr)
		var parsed map[string]any
		require.NoError(t, json.Unmarshal([]byte(stdout), &parsed), "%v json invalid", args)
		assert.Empty(t, parsed["errors"].([]any))
		assert.Len(t, parsed["warnings"].([]any), 1)
	}
}

func TestCheckRootFlagMapping(t *testing.T) {
	testCases := []struct {
		name         string
		args         []string
		wantExplicit bool
		wantPath     string
	}{
		{name: "global root before command", args: []string{testRootFlag, testCustomRoot, testCheckCommand}, wantExplicit: true, wantPath: testCustomRoot},
		{name: "root after command", args: []string{testCheckCommand, testRootFlag, testCustomRoot}, wantExplicit: true, wantPath: testCustomRoot},
		{name: "no explicit root", args: []string{testCheckCommand}, wantExplicit: false, wantPath: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			source := &recordingSource{}
			code, stdout, stderr := runArgs(t, source, testCase.args...)
			require.Equal(t, 0, code, "args %v stdout %q stderr %q", testCase.args, stdout, stderr)
			assert.NotEmpty(t, stdout)
			assert.Empty(t, stderr)
			assert.Equal(t, testCase.wantExplicit, source.request.Root.Explicit)
			assert.Equal(t, testCase.wantPath, source.request.Root.Path)
		})
	}
}

func TestCheckInvocationAndOutputFailures(t *testing.T) {
	code, stdout, stderr := runArgs(t, &recordingSource{}, testCheckCommand, testFormatFlag, "yaml")
	require.Equal(t, 2, code)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "format must be text or json")

	code, stdout, stderr = runArgs(t, &recordingSource{err: errors.New("root unavailable")}, testDoctorCommand)
	require.Equal(t, 2, code)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "Error: root unavailable")

	var stdoutBuffer, stderrBuffer bytes.Buffer
	cli := cobracli.New(testIdentity(), check.New(&recordingSource{snapshot: mixedFindingSnapshot()}, noEnvPresence{}, noopInspector{}), noopInitializer{}, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, noopScopes{}, noopSkillProfiles{}, noopSkills{}, noopSync{}, noopApply{},
		output.New(failingWriter{}), nil, &stdoutBuffer, &stderrBuffer)
	code = cli.Run(context.Background(), []string{testCheckCommand, testFormatFlag, testJSONFormat})
	require.Equal(t, 2, code)
	assert.Contains(t, stderrBuffer.String(), testOutputUnavailable)
}
