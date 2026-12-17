package cobra_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application"
	"github.com/soulcodex/chameleon/internal/application/check"
)

const (
	versionCommand        = "version"
	versionFlag           = "--version"
	testVersion           = "0.1.0"
	testOutputUnavailable = "output unavailable"
	testRootFlag          = "--root"
	testFormatFlag        = "--format"
	testJSONFormat        = "json"
	testTextFormat        = "text"
	testCheckCommand      = "check"
	testDoctorCommand     = "doctor"
	testInitCommand       = "init"
	testSourceRelease     = "release"
	testCustomRoot        = "custom"
	testHelpFlag          = "--help"
	testManifestFileName  = "chameleon.yaml"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New(testOutputUnavailable)
}

type emptySource struct{}

func (emptySource) Load(context.Context, check.Request) (check.Snapshot, error) {
	return check.Snapshot{}, nil
}

func newChecker() check.UseCase {
	return check.New(emptySource{}, noEnvPresence{})
}

func testIdentity() application.Identity {
	return application.Identity{Product: application.ProductName, Version: testVersion, Source: testSourceRelease}
}

func newCLI(stdout *bytes.Buffer, renderer output.Renderer, stderr *bytes.Buffer) *cobracli.CLI {
	return cobracli.New(testIdentity(), newChecker(), noopInitializer{}, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, renderer, stdout, stderr)
}

func requireExitCode(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Fatalf("exit code = %d, want %d", got, want)
	}
}

func TestRunVersionOutputsInjectedIdentity(t *testing.T) {
	testCases := []struct {
		name string
		args []string
	}{
		{name: "version command", args: []string{versionCommand}},
		{name: "version flag", args: []string{versionFlag}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			renderer := output.New(&stdout)
			cli := newCLI(&stdout, renderer, &stderr)

			exitCode := cli.Run(context.Background(), testCase.args)

			requireExitCode(t, exitCode, cobracli.ExitSuccess)
			if got, want := stdout.String(), "chameleon 0.1.0 (release)\n"; got != want {
				t.Fatalf("stdout = %q, want %q", got, want)
			}
			if stderr.Len() != 0 {
				t.Fatalf("stderr = %q, want empty", stderr.String())
			}
		})
	}
}

func TestRunHelpAndDiscoveryWriteUsageToStdout(t *testing.T) {
	for _, args := range [][]string{{testHelpFlag}, {"help"}} {
		var stdout, stderr bytes.Buffer
		renderer := output.New(&stdout)
		cli := newCLI(&stdout, renderer, &stderr)

		exitCode := cli.Run(context.Background(), args)

		if exitCode != cobracli.ExitSuccess {
			t.Fatalf("args %v exit code = %d, want %d", args, exitCode, cobracli.ExitSuccess)
		}
		help := stdout.String()
		for _, want := range []string{"Usage:", "chameleon", versionFlag, versionCommand, testInitCommand, testCheckCommand, testDoctorCommand, testRootFlag} {
			if !strings.Contains(help, want) {
				t.Fatalf("args %v help missing %q:\n%s", args, want, help)
			}
		}
		for _, unwanted := range []string{"completion", "-v, --version"} {
			if strings.Contains(help, unwanted) {
				t.Fatalf("args %v help unexpectedly contains %q:\n%s", args, unwanted, help)
			}
		}
		if stderr.Len() != 0 {
			t.Fatalf("args %v stderr = %q, want empty", args, stderr.String())
		}
	}
}

func TestRunInvalidInvocationWritesErrorToStderr(t *testing.T) {
	testCases := []struct {
		name string
		args []string
		want string
	}{
		{name: "unknown flag", args: []string{"--unknown"}, want: "unknown flag: --unknown"},
		{name: "unknown command", args: []string{"frobnicate"}, want: `unknown command "frobnicate"`},
		{name: "unexpected version argument", args: []string{versionCommand, "extra"}, want: "unknown command"},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			renderer := output.New(&stdout)
			cli := newCLI(&stdout, renderer, &stderr)

			exitCode := cli.Run(context.Background(), testCase.args)

			requireExitCode(t, exitCode, cobracli.ExitInvocation)
			if stdout.Len() != 0 {
				t.Fatalf("stdout = %q, want empty", stdout.String())
			}
			if !strings.Contains(stderr.String(), testCase.want) {
				t.Fatalf("stderr = %q, want %q", stderr.String(), testCase.want)
			}
		})
	}
}

func TestRunOutputWriteFailureReturnsInvocationExit(t *testing.T) {
	testCases := []struct {
		name string
		args []string
	}{
		{name: "version command", args: []string{versionCommand}},
		{name: "version flag", args: []string{versionFlag}},
		{name: "help flag", args: []string{testHelpFlag}},
		{name: "help command", args: []string{"help"}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var stderr bytes.Buffer
			cli := cobracli.New(testIdentity(), newChecker(), noopInitializer{}, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, output.New(failingWriter{}), failingWriter{}, &stderr)

			exitCode := cli.Run(context.Background(), testCase.args)

			requireExitCode(t, exitCode, cobracli.ExitInvocation)
			if !strings.Contains(stderr.String(), testOutputUnavailable) {
				t.Fatalf("stderr = %q, want output unavailable error", stderr.String())
			}
		})
	}
}
