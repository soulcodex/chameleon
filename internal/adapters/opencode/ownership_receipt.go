package opencode

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var errReceiptEncode = errors.New("encode OpenCode configuration ownership receipt")

// ownershipReceipt is the private, content-free ownership record for one cleaned source/target identity pair.
type ownershipReceipt struct {
	SchemaVersion      int                     `json:"schema_version"`
	IntegrationMode    harness.IntegrationMode `json:"integration_mode"`
	IdentitySHA256     string                  `json:"identity_sha256"`
	ConfigFilename     string                  `json:"config_filename"`
	Profile            string                  `json:"profile"`
	InstructionPath    string                  `json:"instruction_path"`
	InstructionSHA256  string                  `json:"instruction_sha256"`
	Files              []receiptFile           `json:"files"`
	Directories        []receiptDirectory      `json:"directories"`
	BackingDirectories []receiptDirectory      `json:"backing_directories"`
	AgentIDs           []string                `json:"agent_ids"`
	SkillIDs           []string                `json:"skill_ids"`
	MCPServers         []receiptMCP            `json:"mcp_servers"`
}

// receiptFile records one wholly managed file under the selected configuration root.
type receiptFile struct {
	Path   string      `json:"path"`
	SHA256 string      `json:"sha256"`
	Mode   fs.FileMode `json:"mode"`
}

// receiptDirectory records one managed directory under the selected configuration root.
type receiptDirectory struct {
	Path string      `json:"path"`
	Mode fs.FileMode `json:"mode"`
}

// receiptMCP records one owned complete MCP server object value span.
type receiptMCP struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}

// identitySHA256 derives the filename identity from length-framed cleaned absolute source and target roots.
func identitySHA256(sourceRoot, targetRoot string) string {
	hasher := sha256.New()
	var length [8]byte
	for _, value := range []string{sourceRoot, targetRoot} {
		binary.BigEndian.PutUint64(length[:], uint64(len(value)))
		_, _ = hasher.Write(length[:])
		_, _ = hasher.Write([]byte(value))
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

// normalizeReceipt returns deterministic ordered copies without mutating the input.
func normalizeReceipt(receipt ownershipReceipt) ownershipReceipt {
	normalized := receipt
	normalized.Files = append([]receiptFile(nil), receipt.Files...)
	normalized.Directories = append([]receiptDirectory(nil), receipt.Directories...)
	normalized.BackingDirectories = append([]receiptDirectory(nil), receipt.BackingDirectories...)
	normalized.AgentIDs = append([]string(nil), receipt.AgentIDs...)
	normalized.SkillIDs = append([]string(nil), receipt.SkillIDs...)
	normalized.MCPServers = append([]receiptMCP(nil), receipt.MCPServers...)
	sort.Slice(normalized.Files, func(i, j int) bool { return normalized.Files[i].Path < normalized.Files[j].Path })
	sort.Slice(normalized.Directories, func(i, j int) bool {
		return normalized.Directories[i].Path < normalized.Directories[j].Path
	})
	sort.Slice(normalized.BackingDirectories, func(i, j int) bool {
		return normalized.BackingDirectories[i].Path < normalized.BackingDirectories[j].Path
	})
	sort.Strings(normalized.AgentIDs)
	sort.Strings(normalized.SkillIDs)
	sort.Slice(normalized.MCPServers, func(i, j int) bool { return normalized.MCPServers[i].Path < normalized.MCPServers[j].Path })
	if normalized.Files == nil {
		normalized.Files = make([]receiptFile, 0)
	}
	if normalized.Directories == nil {
		normalized.Directories = make([]receiptDirectory, 0)
	}
	if normalized.BackingDirectories == nil {
		normalized.BackingDirectories = make([]receiptDirectory, 0)
	}
	if normalized.AgentIDs == nil {
		normalized.AgentIDs = make([]string, 0)
	}
	if normalized.SkillIDs == nil {
		normalized.SkillIDs = make([]string, 0)
	}
	if normalized.MCPServers == nil {
		normalized.MCPServers = make([]receiptMCP, 0)
	}
	return normalized
}

// receiptSemanticEqual compares normalized receipt meaning regardless of formatting or order.
func receiptSemanticEqual(left, right ownershipReceipt) bool {
	left = normalizeReceipt(left)
	right = normalizeReceipt(right)
	if left.SchemaVersion != right.SchemaVersion || left.IntegrationMode != right.IntegrationMode ||
		left.IdentitySHA256 != right.IdentitySHA256 ||
		left.ConfigFilename != right.ConfigFilename || left.Profile != right.Profile ||
		left.InstructionPath != right.InstructionPath || left.InstructionSHA256 != right.InstructionSHA256 ||
		len(left.Files) != len(right.Files) || len(left.Directories) != len(right.Directories) ||
		len(left.BackingDirectories) != len(right.BackingDirectories) ||
		len(left.AgentIDs) != len(right.AgentIDs) || len(left.SkillIDs) != len(right.SkillIDs) ||
		len(left.MCPServers) != len(right.MCPServers) {
		return false
	}
	for index := range left.Files {
		if left.Files[index] != right.Files[index] {
			return false
		}
	}
	for index := range left.Directories {
		if left.Directories[index] != right.Directories[index] {
			return false
		}
	}
	for index := range left.BackingDirectories {
		if left.BackingDirectories[index] != right.BackingDirectories[index] {
			return false
		}
	}
	for index := range left.AgentIDs {
		if left.AgentIDs[index] != right.AgentIDs[index] {
			return false
		}
	}
	for index := range left.SkillIDs {
		if left.SkillIDs[index] != right.SkillIDs[index] {
			return false
		}
	}
	for index := range left.MCPServers {
		if left.MCPServers[index] != right.MCPServers[index] {
			return false
		}
	}
	return true
}

// encodeReceipt validates and serializes one normalized strict JSON receipt.
func encodeReceipt(receipt ownershipReceipt) ([]byte, error) {
	normalized := normalizeReceipt(receipt)
	if findings := validateReceipt(normalized, ""); len(findings) > 0 {
		return nil, errReceiptEncode
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return nil, errReceiptEncode
	}
	return append(encoded, '\n'), nil
}

// decodeReceipt parses and validates one strict private receipt document.
func decodeReceipt(data []byte, path string) (ownershipReceipt, []diagnostic.Diagnostic) {
	receipt, ok := decodeReceiptDocument(data)
	if !ok {
		return ownershipReceipt{}, invalidReceiptFindings(path)
	}
	if findings := validateReceipt(receipt, path); len(findings) > 0 {
		return ownershipReceipt{}, findings
	}
	return normalizeReceipt(receipt), nil
}

func invalidReceiptFindings(path string) []diagnostic.Diagnostic {
	return []diagnostic.Diagnostic{diagnostic.NewError(
		codeReceiptInvalid, path, diagnostic.Position{}, messageReceiptInvalid, fixReceiptInspect,
	)}
}
