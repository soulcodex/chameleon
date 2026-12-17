package di_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/cmd/di"
	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
)

const (
	diManifestFile = "chameleon.yaml"
	diRootFlag     = "--root"
	diFormatFlag   = "--format"
	diJSONFormat   = "json"
	diTextFormat   = "text"
	diInnerRule    = "rules/inner-only.md"
	diOuterRule    = "rules/outer-only.md"
	diCheckCommand = "check"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func runCLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := di.Run(context.Background(), args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestCLIRootSelectionNearestExplicitAndInvalid(t *testing.T) {
	outer := t.TempDir()
	inner := filepath.Join(outer, "nested", "inner")
	writeFile(t, outer, diManifestFile, "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n  rules:\n    entries:\n      - path: outer-only.md\n")
	writeFile(t, inner, diManifestFile, "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n  rules:\n    entries:\n      - path: inner-only.md\n")
	t.Chdir(inner)

	code, stdout, stderr := runCLI(t, diCheckCommand, diFormatFlag, diJSONFormat)
	if code != cobracli.ExitFindings || stderr != "" {
		t.Fatalf("nearest root = exit %d stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, diInnerRule) || strings.Contains(stdout, diOuterRule) {
		t.Fatalf("nearest root did not select inner harness:\n%s", stdout)
	}

	for _, args := range [][]string{
		{diRootFlag, outer, diCheckCommand, diFormatFlag, diJSONFormat},
		{diCheckCommand, diRootFlag, outer, diFormatFlag, diJSONFormat},
	} {
		code, stdout, stderr := runCLI(t, args...)
		if code != cobracli.ExitFindings || stderr != "" {
			t.Fatalf("%v = exit %d stderr %q", args, code, stderr)
		}
		if !strings.Contains(stdout, diOuterRule) || strings.Contains(stdout, diInnerRule) {
			t.Fatalf("%v did not select explicit outer harness:\n%s", args, stdout)
		}
	}

	invalidDir := t.TempDir()
	code, stdout, stderr = runCLI(t, diRootFlag, invalidDir, diCheckCommand, diFormatFlag, diJSONFormat)
	if code != cobracli.ExitInvocation {
		t.Fatalf("invalid explicit root exit = %d, want %d", code, cobracli.ExitInvocation)
	}
	if stdout != "" || !strings.Contains(stderr, "Error:") {
		t.Fatalf("invalid explicit root stdout %q stderr %q", stdout, stderr)
	}
	if strings.Contains(stdout, diInnerRule) || strings.Contains(stdout, diOuterRule) || strings.Contains(stderr, "outer-only") {
		t.Fatalf("invalid explicit root fell back to another harness: stdout %q stderr %q", stdout, stderr)
	}
}

func TestCLIReportRedactsMCPLiteralValues(t *testing.T) {
	root := t.TempDir()
	validManifest := `api_version: chameleon.soulcodex.link/v1alpha
mcp:
  servers:
    - id: local
      transport: stdio
      command: [example-mcp, --token, SUPER_SECRET_COMMAND_VALUE]
      environment:
        FAKE: {literal: SUPER_SECRET_ENV_VALUE}
`
	writeFile(t, root, diManifestFile, validManifest)
	code, stdout, stderr := runCLI(t, diRootFlag, root, diCheckCommand, diFormatFlag, diJSONFormat)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("valid MCP check = exit %d stderr %q stdout %q", code, stderr, stdout)
	}
	if strings.Contains(stdout, "SUPER_SECRET_COMMAND_VALUE") || strings.Contains(stdout, "SUPER_SECRET_ENV_VALUE") {
		t.Fatalf("clean report echoed configured MCP values:\n%s", stdout)
	}

	invalidManifest := `api_version: chameleon.soulcodex.link/v1alpha
mcp:
  servers:
    - id: bad
      transport: streamable-http
      url: https://user:SUPER_SECRET_URL_VALUE@example.invalid/mcp
      headers:
        Authorization: {literal: SUPER_SECRET_HEADER_VALUE}
      auth:
        mode: headers
        headers:
          Authorization: {literal: SUPER_SECRET_AUTH_VALUE}
`
	writeFile(t, root, diManifestFile, invalidManifest)
	markers := []string{"SUPER_SECRET_URL_VALUE", "SUPER_SECRET_HEADER_VALUE", "SUPER_SECRET_AUTH_VALUE"}
	for _, args := range [][]string{
		{diRootFlag, root, diCheckCommand, diFormatFlag, diJSONFormat},
		{"doctor", diRootFlag, root, diFormatFlag, diTextFormat},
	} {
		code, stdout, stderr := runCLI(t, args...)
		if code != cobracli.ExitFindings {
			t.Fatalf("%v exit = %d, want findings exit, stderr %q", args, code, stderr)
		}
		combined := stdout + stderr
		for _, marker := range markers {
			if strings.Contains(combined, marker) {
				t.Fatalf("%v leaked MCP value %q in output:\n%s", args, marker, combined)
			}
		}
	}
}
