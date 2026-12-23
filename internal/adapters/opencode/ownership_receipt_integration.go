package opencode

import (
	"encoding/json/v2"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type legacyOwnershipReceipt struct {
	SchemaVersion     int                `json:"schema_version"`
	IdentitySHA256    string             `json:"identity_sha256"`
	ConfigFilename    string             `json:"config_filename"`
	Profile           string             `json:"profile"`
	InstructionPath   string             `json:"instruction_path"`
	InstructionSHA256 string             `json:"instruction_sha256"`
	Files             []receiptFile      `json:"files"`
	Directories       []receiptDirectory `json:"directories"`
	AgentIDs          []string           `json:"agent_ids"`
	SkillIDs          []string           `json:"skill_ids"`
	MCPServers        []receiptMCP       `json:"mcp_servers"`
}

func decodeReceiptDocument(data []byte) (ownershipReceipt, bool) {
	var header struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return ownershipReceipt{}, false
	}
	switch header.SchemaVersion {
	case legacyReceiptSchemaVersion:
		var legacy legacyOwnershipReceipt
		if err := json.Unmarshal(data, &legacy, json.RejectUnknownMembers(true)); err != nil {
			return ownershipReceipt{}, false
		}
		return ownershipReceipt{
			SchemaVersion:     legacy.SchemaVersion,
			IntegrationMode:   harness.IntegrationCopy,
			IdentitySHA256:    legacy.IdentitySHA256,
			ConfigFilename:    legacy.ConfigFilename,
			Profile:           legacy.Profile,
			InstructionPath:   legacy.InstructionPath,
			InstructionSHA256: legacy.InstructionSHA256,
			Files:             legacy.Files,
			Directories:       legacy.Directories,
			AgentIDs:          legacy.AgentIDs,
			SkillIDs:          legacy.SkillIDs,
			MCPServers:        legacy.MCPServers,
		}, true
	case receiptSchemaVersion:
		var receipt ownershipReceipt
		if err := json.Unmarshal(data, &receipt, json.RejectUnknownMembers(true)); err != nil {
			return ownershipReceipt{}, false
		}
		return receipt, true
	default:
		return ownershipReceipt{}, false
	}
}

func validReceiptIntegration(receipt ownershipReceipt, files map[string]string) bool {
	if receipt.SchemaVersion == legacyReceiptSchemaVersion {
		return receipt.IntegrationMode == harness.IntegrationCopy && len(receipt.BackingDirectories) == 0
	}
	if receipt.SchemaVersion != receiptSchemaVersion || !receipt.IntegrationMode.Valid() {
		return false
	}
	if len(receipt.BackingDirectories) == 0 {
		return receipt.IntegrationMode == harness.IntegrationCopy
	}
	dirs := make(map[string]bool, len(receipt.BackingDirectories))
	lower := make(map[string]bool, len(receipt.BackingDirectories))
	hasRoot := false
	for _, directory := range receipt.BackingDirectories {
		if directory.Mode != change.DirectoryModePrivate {
			return false
		}
		if directory.Path == "." {
			if hasRoot {
				return false
			}
			hasRoot = true
			continue
		}
		if !skilldomain.ValidResourcePath(directory.Path) {
			return false
		}
		key := strings.ToLower(directory.Path)
		if dirs[directory.Path] || lower[key] {
			return false
		}
		dirs[directory.Path] = true
		lower[key] = true
	}
	if !hasRoot || !validBackingDirectoryClosure(dirs) || !validBackingFileOwnership(dirs, files) {
		return false
	}
	if receipt.IntegrationMode == harness.IntegrationCopy {
		return true
	}
	for file := range files {
		if !backingAncestorsPresent(file, dirs) {
			return false
		}
	}
	return true
}

func validBackingDirectoryClosure(dirs map[string]bool) bool {
	for directory := range dirs {
		parent := directory
		for {
			slash := strings.LastIndex(parent, "/")
			if slash < 0 {
				break
			}
			parent = parent[:slash]
			if !dirs[parent] {
				return false
			}
		}
	}
	return true
}

func validBackingFileOwnership(dirs map[string]bool, files map[string]string) bool {
	for file := range files {
		if dirs[file] {
			return false
		}
		prefix := file + "/"
		for directory := range dirs {
			if strings.HasPrefix(directory, prefix) {
				return false
			}
		}
	}
	return true
}

func backingAncestorsPresent(file string, dirs map[string]bool) bool {
	segments := strings.Split(file, "/")
	for index := 1; index < len(segments); index++ {
		if !dirs[strings.Join(segments[:index], "/")] {
			return false
		}
	}
	return true
}

func buildOwnershipReceipt(
	layout desiredLayout,
	desired desiredApply,
	receipt *ownershipReceipt,
	mode harness.IntegrationMode,
	identity string,
	backingDirs []receiptDirectory,
	configResult reconcileResult,
) ownershipReceipt {
	replacement := ownershipReceipt{
		SchemaVersion:      receiptSchemaVersion,
		IntegrationMode:    mode,
		IdentitySHA256:     identity,
		ConfigFilename:     configResult.Config.Filename,
		Profile:            desired.Profile,
		InstructionPath:    configResult.InstructionPath,
		InstructionSHA256:  configResult.InstructionSHA256,
		Files:              make([]receiptFile, 0, len(layout.Files)),
		Directories:        make([]receiptDirectory, 0),
		BackingDirectories: append([]receiptDirectory(nil), backingDirs...),
		AgentIDs:           append([]string(nil), desired.AgentIDs...),
		SkillIDs:           append([]string(nil), desired.SkillIDs...),
		MCPServers:         append([]receiptMCP(nil), configResult.MCPServers...),
	}
	for _, file := range layout.Files {
		replacement.Files = append(replacement.Files, receiptFile{
			Path: file.Path, SHA256: sha256Hex(file.Data), Mode: file.Mode,
		})
	}
	directories := make(map[string]receiptDirectory)
	if receipt != nil {
		for _, directory := range receipt.Directories {
			directories[directory.Path] = directory
		}
	}
	for _, directory := range layout.OwnedDirs {
		if _, exists := directories[directory]; !exists {
			directories[directory] = receiptDirectory{
				Path: directory, Mode: change.DirectoryModeDefault,
			}
		}
	}
	for _, directory := range directories {
		replacement.Directories = append(replacement.Directories, directory)
	}
	return normalizeReceipt(replacement)
}

func encodeReceiptAction(
	receiptRead receiptState,
	stateFolder harness.Folder,
	identity string,
	existing *ownershipReceipt,
	replacement ownershipReceipt,
) (*change.Action, error) {
	if existing != nil && receiptSemanticEqual(*existing, replacement) {
		return nil, nil
	}
	encoded, err := encodeReceipt(replacement)
	if err != nil {
		return nil, err
	}
	receiptPath := receiptRead.Path
	if receiptPath == "" {
		receiptPath = string(ownershipReceiptPath(stateFolder, identity))
	}
	var action change.Action
	if !receiptRead.snapshot.Exists {
		action = change.CreateAction(receiptPath, encoded)
	} else {
		action = change.ReplaceAction(receiptPath, encoded, receiptRead.snapshot)
	}
	action.Scope = change.ScopeSource
	return &action, nil
}
