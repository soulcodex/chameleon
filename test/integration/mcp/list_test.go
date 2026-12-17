package mcp_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestListIsReadOnlyOrderedAndSafe(t *testing.T) {
	f := newFixture(t)
	f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
		"    - id: zeta\n"+
		"      transport: stdio\n"+
		"      enabled: true\n"+
		"      command: [example-mcp, LIST_ARGV_SENTINEL]\n"+
		"      environment:\n"+
		"        SAFE: {literal: LIST_LITERAL_SENTINEL}\n"+
		"        TOKEN: {env: LIST_ENV_NAME, prefix: 'LIST_PREFIX_SENTINEL '}\n"+
		"    - id: alpha\n"+
		"      transport: streamable-http\n"+
		"      url: https://example.invalid/mcp?value=LIST_URL_SENTINEL\n"+
		"      headers:\n"+
		"        X-Trace: {literal: LIST_HEADER_SENTINEL}\n"+
		"      auth:\n"+
		"        mode: headers\n"+
		"        headers:\n"+
		"          Authorization: {env: LIST_AUTH_ENV, prefix: 'Bearer '}\n")
	before := f.tree()
	report, err := f.list("")
	require.NoError(t, err)
	assert.Empty(t, report.Conflicts)
	require.Len(t, report.Summaries, 2)
	want := []harness.MCPTransport{harness.MCPTransportStdio, harness.MCPTransportHTTP}
	for index, summary := range report.Summaries {
		wantID := harness.PortableID("zeta")
		if index == 1 {
			wantID = mcpIDAlpha
		}
		assert.Equal(t, wantID, summary.ID)
		assert.Equal(t, want[index], summary.Transport)
		assert.Equal(t, index == 0, summary.Enabled)
	}
	rendered := fmt.Sprintf(debugFormat, report)
	for _, marker := range []string{
		"LIST_ARGV_SENTINEL", "LIST_LITERAL_SENTINEL", "LIST_ENV_NAME",
		"LIST_PREFIX_SENTINEL", "LIST_URL_SENTINEL", "LIST_HEADER_SENTINEL", "LIST_AUTH_ENV",
	} {
		assert.False(t, strings.Contains(rendered, marker), "list report leaked configuration value %q", marker)
	}
	single, err := f.list(mcpIDAlpha)
	require.NoError(t, err)
	assert.Empty(t, single.Conflicts)
	require.Len(t, single.Summaries, 1)
	assert.Equal(t, harness.PortableID(mcpIDAlpha), single.Summaries[0].ID)
	assert.Equal(t, harness.MCPTransportHTTP, single.Summaries[0].Transport)
	assert.False(t, single.Summaries[0].Enabled)
	missing, err := f.list(mcpIDMissing)
	require.NoError(t, err)
	require.Len(t, missing.Conflicts, 1)
	assert.Equal(t, "mcp.not_found", missing.Conflicts[0].Code)
	_, err = f.list("Bad Id")
	assert.Error(t, err, "List() accepted invalid id")
	assert.Equal(t, before, f.tree(), "list changed harness tree")
}
