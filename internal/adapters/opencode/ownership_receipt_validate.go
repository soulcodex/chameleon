package opencode

import (
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	digestHexLength = 64
	mcpServerPrefix = "mcp.servers."
)

// validateReceipt checks schema, identity, owned paths, modes, digests and cross-field ownership consistency.
func validateReceipt(receipt ownershipReceipt, path string) []diagnostic.Diagnostic {
	if path == "" {
		path = receiptNamespace
	}
	invalid := func() []diagnostic.Diagnostic { return invalidReceiptFindings(path) }
	if receipt.SchemaVersion != receiptSchemaVersion && receipt.SchemaVersion != legacyReceiptSchemaVersion ||
		!validDigest(receipt.IdentitySHA256) ||
		(receipt.ConfigFilename != configJSONName && receipt.ConfigFilename != configJSONCName) ||
		receipt.InstructionPath != ownedInstructionPath || !validDigest(receipt.InstructionSHA256) ||
		!validReceiptProfile(receipt.Profile) {
		return invalid()
	}
	files := make(map[string]string, len(receipt.Files))
	lowerFiles := make(map[string]string, len(receipt.Files))
	fileIDs := make(map[string]bool)
	skillFileIDs := make(map[string]bool)
	directoryPaths := make(map[string]string, len(receipt.Directories))
	lowerDirectories := make(map[string]string, len(receipt.Directories))
	if validateReceiptFiles(receipt.Files, files, lowerFiles, fileIDs, skillFileIDs) {
		return invalid()
	}
	if validateReceiptDirectories(receipt.Directories, directoryPaths, lowerDirectories) {
		return invalid()
	}
	if !validReceiptIntegration(receipt, files) {
		return invalid()
	}
	if !commandFilePresent(files) || !receiptIDsMatch(receipt.AgentIDs, fileIDs) ||
		!receiptIDsMatch(receipt.SkillIDs, skillFileIDs) || !receiptMCPValid(receipt.MCPServers) {
		return invalid()
	}
	if receiptPathsConflict(lowerFiles, directoryPaths, lowerDirectories) {
		return invalid()
	}
	if receiptParentsListed(files, directoryPaths, lowerDirectories) {
		return invalid()
	}
	return nil
}

func validateReceiptFiles(
	entries []receiptFile,
	files map[string]string,
	lowerFiles map[string]string,
	agentIDs map[string]bool,
	skillIDs map[string]bool,
) bool {
	for _, file := range entries {
		if !skilldomain.ValidResourcePath(file.Path) || !validDigest(file.SHA256) ||
			!change.ValidDesiredMode(file.Mode) {
			return true
		}
		if _, exists := files[file.Path]; exists {
			return true
		}
		key := strings.ToLower(file.Path)
		if _, exists := lowerFiles[key]; exists {
			return true
		}
		files[file.Path] = file.SHA256
		lowerFiles[key] = file.Path
		switch {
		case strings.HasPrefix(file.Path, ownedHarnessRoot+"/"):
			if file.Mode != change.FileModeRegular {
				return true
			}
		case strings.HasPrefix(file.Path, ownedAgentsRoot+"/"):
			id, ok := receiptAgentID(file.Path)
			if !ok || file.Mode != change.FileModeRegular {
				return true
			}
			agentIDs[id] = true
		case strings.HasPrefix(file.Path, ownedSkillsRoot+"/"):
			id, ok := receiptSkillID(file.Path)
			if !ok {
				return true
			}
			skillIDs[id] = true
		default:
			return true
		}
	}
	return false
}

func validateReceiptDirectories(
	entries []receiptDirectory,
	paths map[string]string,
	lower map[string]string,
) bool {
	for _, directory := range entries {
		if !skilldomain.ValidResourcePath(directory.Path) || directory.Mode != change.DirectoryModeDefault {
			return true
		}
		if _, exists := paths[directory.Path]; exists {
			return true
		}
		key := strings.ToLower(directory.Path)
		if _, exists := lower[key]; exists {
			return true
		}
		if !validOwnedDirectoryPath(directory.Path) {
			return true
		}
		paths[directory.Path] = directory.Path
		lower[key] = directory.Path
	}
	return false
}

func validOwnedDirectoryPath(path string) bool {
	if path == ownedHarnessRoot || strings.HasPrefix(path, ownedHarnessRoot+"/") {
		return true
	}
	if !strings.HasPrefix(path, ownedSkillsRoot+"/") {
		return false
	}
	rest := path[len(ownedSkillsRoot+"/"):]
	id, remaining, _ := strings.Cut(rest, "/")
	return harness.ValidPortableID(id) && (remaining == "" || skilldomain.ValidResourcePath(remaining))
}

func receiptAgentID(path string) (string, bool) {
	rest := path[len(ownedAgentsRoot+"/"):]
	if !strings.HasSuffix(rest, agentMarkdownExt) || strings.Contains(rest, "/") {
		return "", false
	}
	id := strings.TrimSuffix(rest, agentMarkdownExt)
	return id, harness.ValidPortableID(id)
}

func receiptSkillID(path string) (string, bool) {
	rest := path[len(ownedSkillsRoot+"/"):]
	id, resource, ok := strings.Cut(rest, "/")
	if !ok || resource == "" || !harness.ValidPortableID(id) || !skilldomain.ValidResourcePath(resource) {
		return "", false
	}
	return id, true
}

func commandFilePresent(files map[string]string) bool {
	_, ok := files[ownedInstructionPath]
	return ok
}

func receiptIDsMatch(ids []string, derived map[string]bool) bool {
	if len(ids) != len(derived) {
		return false
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !harness.ValidPortableID(id) || seen[id] || !derived[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func receiptMCPValid(entries []receiptMCP) bool {
	seen := make(map[string]bool, len(entries))
	for _, entry := range entries {
		if !validDigest(entry.SHA256) || !strings.HasPrefix(entry.Path, mcpServerPrefix) {
			return false
		}
		id := strings.TrimPrefix(entry.Path, mcpServerPrefix)
		if !harness.ValidPortableID(id) || strings.Contains(id, ".") || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}

func receiptPathsConflict(
	lowerFiles map[string]string,
	directories map[string]string,
	lowerDirectories map[string]string,
) bool {
	for lowerFile, file := range lowerFiles {
		if _, exists := lowerDirectories[lowerFile]; exists {
			return true
		}
		segments := strings.Split(strings.ToLower(file), "/")
		for index := 1; index < len(segments); index++ {
			ancestor := strings.Join(segments[:index], "/")
			if _, exists := lowerFiles[ancestor]; exists {
				return true
			}
		}
		prefix := lowerFile + "/"
		for lower := range lowerFiles {
			if strings.HasPrefix(lower, prefix) {
				return true
			}
		}
		for lower := range lowerDirectories {
			if strings.HasPrefix(lower, prefix) {
				return true
			}
		}
	}
	for directory := range directories {
		segments := strings.Split(strings.ToLower(directory), "/")
		for index := 1; index < len(segments); index++ {
			ancestor := strings.Join(segments[:index], "/")
			if _, exists := lowerFiles[ancestor]; exists {
				return true
			}
		}
	}
	return false
}

func receiptParentsListed(files map[string]string, directories, lowerDirectories map[string]string) bool {
	for file := range files {
		if !receiptParentsPresent(file, directories, lowerDirectories) {
			return true
		}
	}
	for directory := range directories {
		if directory == ownedHarnessRoot {
			continue
		}
		if strings.HasPrefix(directory, ownedSkillsRoot+"/") {
			rest := strings.TrimPrefix(directory, ownedSkillsRoot+"/")
			if !strings.Contains(rest, "/") {
				continue
			}
		}
		if !receiptParentsPresent(directory, directories, lowerDirectories) {
			return true
		}
	}
	return false
}

func receiptParentsPresent(path string, directories, lowerDirectories map[string]string) bool {
	parent := path
	for {
		slash := strings.LastIndex(parent, "/")
		if slash < 0 {
			return true
		}
		parent = parent[:slash]
		if parent == ownedAgentsRoot || parent == ownedSkillsRoot || parent == "chameleon" {
			return true
		}
		if _, exists := lowerDirectories[strings.ToLower(parent)]; !exists {
			return false
		}
		if _, exists := directories[parent]; !exists {
			return false
		}
		if parent == ownedHarnessRoot || parent == ownedAgentsRoot || parent == ownedSkillsRoot {
			return true
		}
	}
}

func validReceiptProfile(profile string) bool {
	return profile == "" || harness.ValidPortableID(profile)
}

func validDigest(value string) bool {
	if len(value) != digestHexLength {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if character >= '0' && character <= '9' || character >= 'a' && character <= 'f' {
			continue
		}
		return false
	}
	return true
}
