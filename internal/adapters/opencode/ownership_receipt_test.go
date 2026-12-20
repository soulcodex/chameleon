package opencode

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testDigest             = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	receiptTestPath        = "receipt.json"
	receiptInstructionPath = "chameleon/harness/AGENTS.md"
)

func validReceipt() ownershipReceipt {
	return ownershipReceipt{
		SchemaVersion:     receiptSchemaVersion,
		IdentitySHA256:    identitySHA256("/source", "/target"),
		ConfigFilename:    configJSONCName,
		Profile:           "work",
		InstructionPath:   ownedInstructionPath,
		InstructionSHA256: testDigest,
		Files: []receiptFile{
			{Path: receiptInstructionPath, SHA256: testDigest, Mode: change.FileModeRegular},
			{Path: "agents/architect.md", SHA256: testDigest, Mode: change.FileModeRegular},
			{Path: "skills/shared-tool/SKILL.md", SHA256: testDigest, Mode: change.FileModeExecutable},
		},
		Directories: []receiptDirectory{
			{Path: "chameleon/harness", Mode: change.DirectoryModeDefault},
			{Path: "skills/shared-tool", Mode: change.DirectoryModeDefault},
		},
		AgentIDs: []string{"architect"},
		SkillIDs: []string{"shared-tool"},
		MCPServers: []receiptMCP{
			{Path: "mcp.servers.local-tool", SHA256: testDigest},
		},
	}
}

func TestReceiptEncodeDecodeSemanticEqualityAndIdentityFraming(t *testing.T) {
	receipt := validReceipt()
	encoded, err := encodeReceipt(receipt)
	require.NoError(t, err)
	decoded, findings := decodeReceipt(encoded, receiptTestPath)
	require.Empty(t, findings)
	expected := ownershipReceipt{
		SchemaVersion:     1,
		IdentitySHA256:    "e65da8ff614c49b45bee4df940305bcd555b0192cdcf08514133f3c193d0c623",
		ConfigFilename:    "opencode.jsonc",
		Profile:           "work",
		InstructionPath:   receiptInstructionPath,
		InstructionSHA256: testDigest,
		Files: []receiptFile{
			{Path: "agents/architect.md", SHA256: testDigest, Mode: 0o644},
			{Path: receiptInstructionPath, SHA256: testDigest, Mode: 0o644},
			{Path: "skills/shared-tool/SKILL.md", SHA256: testDigest, Mode: 0o755},
		},
		Directories: []receiptDirectory{
			{Path: "chameleon/harness", Mode: 0o755},
			{Path: "skills/shared-tool", Mode: 0o755},
		},
		AgentIDs: []string{"architect"},
		SkillIDs: []string{"shared-tool"},
		MCPServers: []receiptMCP{
			{Path: "mcp.servers.local-tool", SHA256: testDigest},
		},
	}
	assert.Equal(t, expected, decoded)
	assert.NotEqual(t, identitySHA256("ab", "c"), identitySHA256("a", "bc"))
	assert.Len(t, identitySHA256("/source", "/target"), 64)
	assert.NotEqual(t, ownershipReceiptPath(harness.DefaultStateFolder, identitySHA256("/a", "/b")),
		ownershipReceiptPath(harness.DefaultStateFolder, identitySHA256("/a/", "/b")))
}

func TestReceiptRejectsStrictJSONMalformedAndContradictoryOwnership(t *testing.T) {
	receipt := validReceipt()
	encoded, err := encodeReceipt(receipt)
	require.NoError(t, err)
	text := string(encoded)
	cases := []struct {
		name string
		data string
	}{
		{name: "unknown member", data: strings.Replace(text, `"schema_version":1`, `"schema_version":1,"unknown":true`, 1)},
		{name: "duplicate member", data: strings.Replace(text, `"schema_version":1`, `"schema_version":1,"schema_version":1`, 1)},
		{name: "fractional mode", data: strings.Replace(text, `"mode":420`, `"mode":420.5`, 1)},
		{name: "truncated", data: text[:len(text)/2]},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, findings := decodeReceipt([]byte(testCase.data), receiptTestPath)
			require.Len(t, findings, 1)
			assert.Equal(t, codeReceiptInvalid, findings[0].Code)
		})
	}

	mutations := []struct {
		name   string
		mutate func(*ownershipReceipt)
	}{
		{name: "unsupported version", mutate: func(r *ownershipReceipt) { r.SchemaVersion = 2 }},
		{name: "bad config filename", mutate: func(r *ownershipReceipt) { r.ConfigFilename = "custom.json" }},
		{name: "bad instruction path", mutate: func(r *ownershipReceipt) { r.InstructionPath = "other/AGENTS.md" }},
		{name: "escaping file", mutate: func(r *ownershipReceipt) { r.Files[0].Path = "../escape" }},
		{name: "contradictory agent ids", mutate: func(r *ownershipReceipt) { r.AgentIDs = []string{"other"} }},
		{name: "missing instruction file", mutate: func(r *ownershipReceipt) { r.Files = r.Files[1:] }},
		{name: "file and directory conflict", mutate: func(r *ownershipReceipt) {
			r.Directories = append(r.Directories, receiptDirectory{
				Path: receiptInstructionPath, Mode: change.DirectoryModeDefault,
			})
		}},
		{name: "bad MCP key", mutate: func(r *ownershipReceipt) {
			r.MCPServers = []receiptMCP{{Path: "mcp.servers.Bad", SHA256: testDigest}}
		}},
		{name: "non-private file mode for directory", mutate: func(r *ownershipReceipt) {
			r.Directories[0].Mode = change.DirectoryModePrivate
		}},
	}
	for _, testCase := range mutations {
		t.Run(testCase.name, func(t *testing.T) {
			mutated := validReceipt()
			testCase.mutate(&mutated)
			findings := validateReceipt(mutated, receiptTestPath)
			require.NotEmpty(t, findings)
			assert.Equal(t, codeReceiptInvalid, findings[0].Code)
		})
	}
}
