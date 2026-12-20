package cobra_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	return check.New(emptySource{}, noEnvPresence{}, noopInspector{})
}

func testIdentity() application.Identity {
	return application.Identity{Product: application.ProductName, Version: testVersion, Source: testSourceRelease}
}

func newCLI(stdout *bytes.Buffer, renderer output.Renderer, stderr *bytes.Buffer) *cobracli.CLI {
	return cobracli.New(testIdentity(), newChecker(), noopInitializer{}, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, noopScopes{}, noopSkillProfiles{}, noopSkills{}, noopSync{}, noopApply{}, renderer, nil, stdout, stderr)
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

			require.Equal(t, 0, exitCode)
			assert.Equal(t, "chameleon 0.1.0 (release)\n", stdout.String())
			assert.Empty(t, stderr.String())
		})
	}
}

func TestRunHelpAndDiscoveryWriteUsageToStdout(t *testing.T) {
	for _, args := range [][]string{{testHelpFlag}, {"help"}} {
		var stdout, stderr bytes.Buffer
		renderer := output.New(&stdout)
		cli := newCLI(&stdout, renderer, &stderr)

		exitCode := cli.Run(context.Background(), args)

		require.Equal(t, 0, exitCode, "args %v exit code", args)
		help := stdout.String()
		for _, want := range []string{"Usage:", "chameleon", versionFlag, versionCommand, testInitCommand, testCheckCommand, testDoctorCommand, testRootFlag} {
			assert.Contains(t, help, want)
		}
		for _, unwanted := range []string{"completion", "-v, --version"} {
			assert.NotContains(t, help, unwanted)
		}
		assert.Empty(t, stderr.String())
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

			require.Equal(t, 2, exitCode)
			assert.Empty(t, stdout.String())
			assert.Contains(t, stderr.String(), testCase.want)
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
			cli := cobracli.New(testIdentity(), newChecker(), noopInitializer{}, noopRules{}, noopAgents{}, noopMCP{}, noopMCP{}, noopScopes{}, noopSkillProfiles{}, noopSkills{}, noopSync{}, noopApply{}, output.New(failingWriter{}), nil, failingWriter{}, &stderr)

			exitCode := cli.Run(context.Background(), testCase.args)

			require.Equal(t, 2, exitCode)
			assert.Contains(t, stderr.String(), testOutputUnavailable)
		})
	}
}
