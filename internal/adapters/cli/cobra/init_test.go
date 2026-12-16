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
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
)

type scriptedInitializer struct {
	request initialize.Request
	report  initialize.Report
	err     error
	calls   int
}

func (s *scriptedInitializer) Init(_ context.Context, request initialize.Request) (initialize.Report, error) {
	s.calls++
	s.request = request
	return s.report, s.err
}

func newInitCLI(initializer cobracli.Initializer, stdout, stderr *bytes.Buffer) *cobracli.CLI {
	service := application.New(buildversion.Info{Version: testVersion, Source: testSourceRelease})
	return cobracli.New(service, newChecker(), initializer, output.New(stdout), stdout, stderr)
}

func runInitCLI(t *testing.T, initializer *scriptedInitializer, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := newInitCLI(initializer, &stdout, &stderr).Run(context.Background(), args)
	return code, stdout.String(), stderr.String()
}

func TestInitMapsPositionalFlagsAndJSON(t *testing.T) {
	initializer := &scriptedInitializer{report: initialize.Report{
		DryRun:   true,
		Proposed: []change.Summary{{Kind: change.Create, Path: testManifestFileName}},
	}}
	code, stdout, stderr := runInitCLI(t, initializer,
		testInitCommand, "harness", "--omit-router-file", "--dry-run", testFormatFlag, testJSONFormat)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("init json = exit %d stderr %q", code, stderr)
	}
	if initializer.calls != 1 || initializer.request.Selection.Positional != "harness" ||
		initializer.request.Selection.Explicit || !initializer.request.OmitRouterFile || !initializer.request.DryRun {
		t.Fatalf("mapped request = %#v", initializer.request)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Fatalf("init json invalid: %v output=%q", err, stdout)
	}
	for _, key := range []string{"dry_run", "conflicts", "proposed", "committed", "failed", "remaining"} {
		if _, ok := parsed[key]; !ok {
			t.Fatalf("init json missing key %q: %#v", key, parsed)
		}
	}
	if parsed["dry_run"] != true {
		t.Fatalf("dry_run = %#v", parsed["dry_run"])
	}
	proposed := parsed["proposed"].([]any)
	first := proposed[0].(map[string]any)
	if first["kind"] != "create" || first["path"] != testManifestFileName {
		t.Fatalf("proposed action = %#v", first)
	}

	rootInitializer := &scriptedInitializer{report: initialize.Report{Proposed: []change.Summary{}}}
	code, stdout, stderr = runInitCLI(t, rootInitializer, testRootFlag, testCustomRoot, testInitCommand)
	if code != cobracli.ExitSuccess || stdout == "" || stderr != "" {
		t.Fatalf("init --root = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !rootInitializer.request.Selection.Explicit || rootInitializer.request.Selection.Path != testCustomRoot ||
		rootInitializer.request.Selection.Positional != "" {
		t.Fatalf("root selection = %#v", rootInitializer.request.Selection)
	}
}

func TestInitInvocationAndSchemaErrors(t *testing.T) {
	invalidFormat := &scriptedInitializer{}
	code, stdout, stderr := runInitCLI(t, invalidFormat, testInitCommand, testFormatFlag, "yaml")
	if code != cobracli.ExitInvocation || stdout != "" || !strings.Contains(stderr, "format must be text or json") || invalidFormat.calls != 0 {
		t.Fatalf("invalid format = exit %d stdout %q stderr %q calls=%d", code, stdout, stderr, invalidFormat.calls)
	}
	tooMany := &scriptedInitializer{}
	code, stdout, stderr = runInitCLI(t, tooMany, testInitCommand, "one", "two")
	if code != cobracli.ExitInvocation || stdout != "" || stderr == "" || tooMany.calls != 0 {
		t.Fatalf("too many args = exit %d stdout %q stderr %q calls=%d", code, stdout, stderr, tooMany.calls)
	}
	ambiguous := &scriptedInitializer{err: initialize.ErrAmbiguousRoot}
	code, stdout, stderr = runInitCLI(t, ambiguous, testRootFlag, testCustomRoot, testInitCommand, "target")
	if code != cobracli.ExitInvocation || stdout != "" || !strings.Contains(stderr, "positional path and --root") {
		t.Fatalf("ambiguous = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !ambiguous.request.Selection.Explicit || ambiguous.request.Selection.Path != testCustomRoot ||
		ambiguous.request.Selection.Positional != "target" {
		t.Fatalf("ambiguous request = %#v", ambiguous.request.Selection)
	}
	schemaFailure := &scriptedInitializer{err: errors.New("schema identity is not configured")}
	code, stdout, stderr = runInitCLI(t, schemaFailure, testInitCommand)
	if code != cobracli.ExitInvocation || stdout != "" || !strings.Contains(stderr, "Error: schema identity is not configured") {
		t.Fatalf("schema error = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestInitConflictRendersReportAndExitFindings(t *testing.T) {
	initializer := &scriptedInitializer{report: initialize.Report{
		DryRun: true,
		Conflicts: []diagnostic.Diagnostic{diagnostic.NewError(
			"init.manifest_exists", testManifestFileName, diagnostic.Position{},
			"Existing manifest conflicts with init.", "Remove the manifest explicitly.",
		)},
	}}
	code, stdout, stderr := runInitCLI(t, initializer, testInitCommand)
	if code != cobracli.ExitFindings || stderr != "" {
		t.Fatalf("conflict = exit %d stderr %q", code, stderr)
	}
	for _, want := range []string{"Conflicts (1):", "[init.manifest_exists] chameleon.yaml", "Proposed (0):", "Fix:"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("conflict text missing %q:\n%s", want, stdout)
		}
	}
}

func TestInitPartialCommitRendersBeforeError(t *testing.T) {
	initializer := &scriptedInitializer{
		report: initialize.Report{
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
	if code != cobracli.ExitInvocation {
		t.Fatalf("partial commit exit = %d, want %d", code, cobracli.ExitInvocation)
	}
	for _, want := range []string{"Proposed (2):", "Committed (1):", "Failed (1):", "create b.txt", "Remaining (0):"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("partial report missing %q:\n%s", want, stdout)
		}
	}
	if !strings.Contains(stderr, "Error: partial commit failed") {
		t.Fatalf("concise error missing: %q", stderr)
	}
	var outputBuffer, errorBuffer bytes.Buffer
	service := application.New(buildversion.Info{Version: testVersion, Source: testSourceRelease})
	cli := cobracli.New(service, newChecker(), &scriptedInitializer{report: initializer.report},
		output.New(failingWriter{}), &outputBuffer, &errorBuffer)
	code = cli.Run(context.Background(), []string{testInitCommand})
	if code != cobracli.ExitInvocation || !strings.Contains(errorBuffer.String(), testOutputUnavailable) {
		t.Fatalf("report write failure = exit %d stderr %q", code, errorBuffer.String())
	}
}

func TestInitHelpShowsLocalFlags(t *testing.T) {
	initializer := &scriptedInitializer{}
	code, stdout, stderr := runInitCLI(t, initializer, testInitCommand, testHelpFlag)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("init help = exit %d stderr %q", code, stderr)
	}
	for _, want := range []string{"init [path]", "--omit-router-file", "--dry-run", testFormatFlag} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("init help missing %q:\n%s", want, stdout)
		}
	}
	if initializer.calls != 0 {
		t.Fatalf("init help invoked use case %d times", initializer.calls)
	}
}
