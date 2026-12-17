package mcp_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

const (
	testExampleCommand = "example-mcp"
	testIDOne          = "one"
	testIDTwo          = "two"
	testIDMissing      = "missing"
	testIDFile         = "file"
	testIDEscape       = "escape"
	testEnvMissingCode = "mcp.environment_missing"
	testDuplicateCode  = "mcp.duplicate_id"
	testCwdMissingCode = "mcp.cwd_missing"
	testCwdNotDirCode  = "mcp.cwd_not_directory"
	testCwdEscapeCode  = "mcp.cwd_escape"
)

type namePresence map[string]bool

func (p namePresence) Has(name string) bool {
	return p[name]
}

func TestValidateReportsDuplicatePortableIDs(t *testing.T) {
	registry := harness.MCPRegistry{Servers: []harness.MCPServer{
		{ID: testIDOne, Transport: harness.MCPTransportStdio},
		{ID: testIDTwo, Transport: harness.MCPTransportStdio},
		{ID: testIDOne, Transport: harness.MCPTransportStdio},
	}}
	findings := mcpdomain.Validate(registry)
	if len(findings) != 1 || findings[0].Severity != diagnostic.Error ||
		findings[0].Code != testDuplicateCode || findings[0].Path != harness.ManifestFileName {
		t.Fatalf("duplicate findings = %#v", findings)
	}
	ordered := harness.MCPRegistry{Servers: []harness.MCPServer{
		{ID: testIDTwo, Transport: harness.MCPTransportHTTP, Enabled: true},
		{ID: testIDOne, Transport: harness.MCPTransportStdio},
	}}
	if len(mcpdomain.Validate(ordered)) != 0 {
		t.Fatal("unique registry reported duplicate ids")
	}
	summaries := mcpdomain.Summaries(ordered)
	if len(summaries) != 2 || summaries[0].ID != testIDTwo || summaries[0].Transport != harness.MCPTransportHTTP ||
		!summaries[0].Enabled || summaries[1].ID != testIDOne || summaries[1].Enabled {
		t.Fatalf("summaries = %#v", summaries)
	}
}

func TestFindingsReportPresenceAndPlainHTTPWithoutValues(t *testing.T) {
	const (
		literalSecret = "LITERAL_VALUE_SENTINEL"
		prefixSecret  = "PREFIX_VALUE_SENTINEL"
		presentName   = "PRESENT_TOKEN"
		missingName   = "MISSING_TOKEN"
		authName      = "AUTH_TOKEN"
	)
	registry := harness.MCPRegistry{Servers: []harness.MCPServer{
		{
			ID:        "stdio-enabled",
			Transport: harness.MCPTransportStdio,
			Enabled:   true,
			Command:   []string{testExampleCommand},
			Environment: map[string]harness.MCPValue{
				"SAFE":      {Kind: harness.MCPValueLiteral, Literal: literalSecret},
				presentName: {Kind: harness.MCPValueEnvironment, Env: presentName},
				missingName: {Kind: harness.MCPValueEnvironment, Env: missingName},
				"PREFIXED":  {Kind: harness.MCPValueEnvironment, Env: presentName, Prefix: prefixSecret},
			},
		},
		{
			ID:        "stdio-disabled",
			Transport: harness.MCPTransportStdio,
			Command:   []string{testExampleCommand},
			Environment: map[string]harness.MCPValue{
				"DISABLED_TOKEN": {Kind: harness.MCPValueEnvironment, Env: "DISABLED_TOKEN"},
			},
		},
		{
			ID:        "http-enabled",
			Transport: harness.MCPTransportHTTP,
			Enabled:   true,
			URL:       "http://example.invalid/mcp",
			Headers: map[string]harness.MCPValue{
				"X-Trace": {Kind: harness.MCPValueLiteral, Literal: literalSecret},
				authName:  {Kind: harness.MCPValueEnvironment, Env: authName},
			},
			Auth: harness.MCPAuth{
				Mode:    harness.MCPAuthHeaders,
				Headers: map[string]harness.MCPEnvRef{"Authorization": {Env: authName, Prefix: prefixSecret}},
			},
		},
		{
			ID:        "http-loopback",
			Transport: harness.MCPTransportHTTP,
			URL:       "http://127.0.0.1:9/mcp",
		},
		{
			ID:        "http-ipv6-loopback",
			Transport: harness.MCPTransportHTTP,
			URL:       "http://[::1]:9/mcp",
		},
		{
			ID:        "http-localhost",
			Transport: harness.MCPTransportHTTP,
			URL:       "http://localhost:9/mcp",
		},
		{
			ID:        "http-https",
			Transport: harness.MCPTransportHTTP,
			URL:       "https://example.invalid/mcp",
		},
	}}
	findings := mcpdomain.Findings(registry, namePresence{presentName: true}, nil)
	var errors, warnings []diagnostic.Diagnostic
	for _, finding := range findings {
		if finding.Severity == diagnostic.Error {
			errors = append(errors, finding)
		} else {
			warnings = append(warnings, finding)
		}
	}
	if len(errors) != 2 {
		t.Fatalf("errors = %#v, want missing names on enabled stdio and HTTP", errors)
	}
	for _, finding := range errors {
		if finding.Code != testEnvMissingCode || finding.Severity != diagnostic.Error {
			t.Fatalf("unexpected error finding = %#v", finding)
		}
	}
	if !strings.Contains(errors[0].Message, missingName) {
		t.Fatalf("enabled error message = %q, want missing name", errors[0].Message)
	}
	var warningCodes []string
	for _, finding := range warnings {
		warningCodes = append(warningCodes, finding.Code)
	}
	joined := strings.Join(warningCodes, ",")
	if strings.Count(joined, testEnvMissingCode) != 1 ||
		strings.Count(joined, "mcp.insecure_http") != 1 {
		t.Fatalf("warnings = %#v, want disabled missing-name and insecure-http warnings", warnings)
	}
	for _, finding := range warnings {
		if finding.Code == testEnvMissingCode && finding.Severity != diagnostic.Warning {
			t.Fatalf("disabled missing name finding = %#v, want warning", finding)
		}
		if finding.Code == "mcp.insecure_http" && !strings.Contains(finding.Message, "http-enabled") {
			t.Fatalf("insecure warning = %#v, want nonloopback server summary", finding)
		}
	}
	rendered := fmt.Sprintf("%#v", findings)
	for _, secret := range []string{literalSecret, prefixSecret} {
		if strings.Contains(rendered, secret) {
			t.Fatalf("findings leaked value %q: %s", secret, rendered)
		}
	}
}

func TestFindingsReportCwdStates(t *testing.T) {
	registry := harness.MCPRegistry{Servers: []harness.MCPServer{
		{
			ID:               "root",
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Set: true, Root: true},
		},
		{
			ID:               "present",
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Set: true, Path: "tools"},
		},
		{
			ID:               testIDMissing,
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Set: true, Path: testIDMissing},
		},
		{
			ID:               testIDFile,
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Set: true, Path: testIDFile},
		},
		{
			ID:               testIDEscape,
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Set: true, Path: testIDEscape},
		},
	}}
	states := map[harness.PortableID]mcpdomain.DirectoryState{
		"present":     mcpdomain.DirectoryPresent,
		testIDMissing: mcpdomain.DirectoryMissing,
		testIDFile:    mcpdomain.DirectoryNotDirectory,
		testIDEscape:  mcpdomain.DirectoryEscape,
	}
	findings := mcpdomain.Findings(registry, namePresence{}, states)
	wantCodes := []string{testCwdMissingCode, testCwdNotDirCode, testCwdEscapeCode}
	if len(findings) != len(wantCodes) {
		t.Fatalf("cwd findings = %#v, want codes %v", findings, wantCodes)
	}
	for index, want := range wantCodes {
		if findings[index].Code != want || findings[index].Severity != diagnostic.Error ||
			findings[index].Path != harness.ManifestFileName {
			t.Fatalf("finding[%d] = %#v, want %s error", index, findings[index], want)
		}
	}
}
