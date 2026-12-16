package cobra_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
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
	service := application.New(buildversion.Info{Version: testVersion, Source: testSourceRelease})
	return cobracli.New(service, check.New(source), noopInitializer{}, output.New(stdout), stdout, stderr)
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
	if code != cobracli.ExitFindings || stderr != "" {
		t.Fatalf("check json = exit %d stderr %q, want exit 1 clean stderr", code, stderr)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Fatalf("check json output invalid: %v, output %q", err, stdout)
	}
	errorsList := parsed["errors"].([]any)
	warningsList := parsed["warnings"].([]any)
	if len(errorsList) != 1 || len(warningsList) != 1 {
		t.Fatalf("json report = %#v, want one error and one warning", parsed)
	}
	firstError := errorsList[0].(map[string]any)
	for _, key := range []string{"code", "severity", "path", "location", "message", "fix"} {
		if _, ok := firstError[key]; !ok {
			t.Fatalf("diagnostic missing snake_case key %q: %#v", key, firstError)
		}
	}
	if firstError["code"] != "rule.profile_type" || firstError["severity"] != "error" ||
		firstError["path"] != "rules/a.md" || firstError["location"] != "line 1, column 1" {
		t.Fatalf("first error = %#v", firstError)
	}
	firstWarning := warningsList[0].(map[string]any)
	if firstWarning["code"] != "okf.status_unknown" || firstWarning["severity"] != "warning" {
		t.Fatalf("first warning = %#v", firstWarning)
	}

	code, stdout, stderr = runArgs(t, &recordingSource{snapshot: mixedFindingSnapshot()}, testDoctorCommand, testFormatFlag, testTextFormat)
	if code != cobracli.ExitFindings || stderr != "" {
		t.Fatalf("doctor text = exit %d stderr %q, want exit 1 clean stderr", code, stderr)
	}
	for _, want := range []string{"Errors (1):", "Warnings (1):", "[rule.profile_type]", "[okf.status_unknown]", "Fix:"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("doctor text missing %q:\n%s", want, stdout)
		}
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
		if code != cobracli.ExitSuccess || stderr != "" {
			t.Fatalf("%v = exit %d stderr %q, want success", args, code, stderr)
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
			t.Fatalf("%v json invalid: %v", args, err)
		}
		if len(parsed["errors"].([]any)) != 0 || len(parsed["warnings"].([]any)) != 1 {
			t.Fatalf("%v report = %#v", args, parsed)
		}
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
			if code != cobracli.ExitSuccess || stdout == "" || stderr != "" {
				t.Fatalf("args %v = exit %d stdout %q stderr %q", testCase.args, code, stdout, stderr)
			}
			if source.request.Root.Explicit != testCase.wantExplicit || source.request.Root.Path != testCase.wantPath {
				t.Fatalf("request root = %#v, want explicit %v path %q", source.request.Root, testCase.wantExplicit, testCase.wantPath)
			}
		})
	}
}

func TestCheckInvocationAndOutputFailures(t *testing.T) {
	code, stdout, stderr := runArgs(t, &recordingSource{}, testCheckCommand, testFormatFlag, "yaml")
	if code != cobracli.ExitInvocation || stdout != "" || !strings.Contains(stderr, "format must be text or json") {
		t.Fatalf("invalid format = exit %d stdout %q stderr %q", code, stdout, stderr)
	}

	code, stdout, stderr = runArgs(t, &recordingSource{err: errors.New("root unavailable")}, testDoctorCommand)
	if code != cobracli.ExitInvocation || stdout != "" || !strings.Contains(stderr, "Error: root unavailable") {
		t.Fatalf("source failure = exit %d stdout %q stderr %q", code, stdout, stderr)
	}

	var stdoutBuffer, stderrBuffer bytes.Buffer
	service := application.New(buildversion.Info{Version: testVersion, Source: testSourceRelease})
	cli := cobracli.New(service, check.New(&recordingSource{snapshot: mixedFindingSnapshot()}), noopInitializer{},
		output.New(failingWriter{}), &stdoutBuffer, &stderrBuffer)
	code = cli.Run(context.Background(), []string{testCheckCommand, testFormatFlag, testJSONFormat})
	if code != cobracli.ExitInvocation || !strings.Contains(stderrBuffer.String(), testOutputUnavailable) {
		t.Fatalf("writer failure = exit %d stdout %q stderr %q", code, stdoutBuffer.String(), stderrBuffer.String())
	}
}
