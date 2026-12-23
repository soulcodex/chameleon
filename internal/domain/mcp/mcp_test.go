package mcp_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.Len(t, findings, 1)
	assert.Equal(t, diagnostic.Error, findings[0].Severity)
	assert.Equal(t, testDuplicateCode, findings[0].Code)
	assert.Equal(t, harness.ManifestFileName, findings[0].Path)
	ordered := harness.MCPRegistry{Servers: []harness.MCPServer{
		{ID: testIDTwo, Transport: harness.MCPTransportHTTP, Enabled: true},
		{ID: testIDOne, Transport: harness.MCPTransportStdio},
	}}
	assert.Empty(t, mcpdomain.Validate(ordered), "unique registry reported duplicate ids")
	summaries := mcpdomain.Summaries(ordered)
	require.Len(t, summaries, 2)
	assert.Equal(t, harness.PortableID(testIDTwo), summaries[0].ID)
	assert.Equal(t, harness.MCPTransportHTTP, summaries[0].Transport)
	assert.True(t, summaries[0].Enabled)
	assert.Equal(t, harness.PortableID(testIDOne), summaries[1].ID)
	assert.False(t, summaries[1].Enabled)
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
	require.Len(t, errors, 2)
	for _, finding := range errors {
		assert.Equal(t, testEnvMissingCode, finding.Code)
		assert.Equal(t, diagnostic.Error, finding.Severity)
	}
	assert.Contains(t, errors[0].Message, missingName)
	var warningCodes []string
	for _, finding := range warnings {
		warningCodes = append(warningCodes, finding.Code)
	}
	joined := strings.Join(warningCodes, ",")
	assert.Equal(t, 1, strings.Count(joined, testEnvMissingCode))
	assert.Equal(t, 1, strings.Count(joined, "mcp.insecure_http"))
	for _, finding := range warnings {
		if finding.Code == testEnvMissingCode {
			assert.Equal(t, diagnostic.Warning, finding.Severity)
		}
		if finding.Code == "mcp.insecure_http" {
			assert.Contains(t, finding.Message, "http-enabled")
		}
	}
	rendered := fmt.Sprintf("%#v", findings)
	assert.NotContains(t, rendered, literalSecret)
	assert.NotContains(t, rendered, prefixSecret)
}

func TestFindingsReportCwdStates(t *testing.T) {
	registry := harness.MCPRegistry{Servers: []harness.MCPServer{
		{
			ID:               "root",
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Kind: harness.MCPWorkingDirectoryRoot},
		},
		{
			ID:               "present",
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Kind: harness.MCPWorkingDirectoryRelative, Path: "tools"},
		},
		{
			ID:               testIDMissing,
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Kind: harness.MCPWorkingDirectoryRelative, Path: testIDMissing},
		},
		{
			ID:               testIDFile,
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Kind: harness.MCPWorkingDirectoryRelative, Path: testIDFile},
		},
		{
			ID:               testIDEscape,
			Transport:        harness.MCPTransportStdio,
			Command:          []string{testExampleCommand},
			WorkingDirectory: harness.MCPWorkingDirectory{Kind: harness.MCPWorkingDirectoryRelative, Path: testIDEscape},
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
	require.Len(t, findings, len(wantCodes))
	for index, want := range wantCodes {
		assert.Equal(t, want, findings[index].Code)
		assert.Equal(t, diagnostic.Error, findings[index].Severity)
		assert.Equal(t, harness.ManifestFileName, findings[index].Path)
	}
}
