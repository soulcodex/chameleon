package opencode

import (
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	// receiptSchemaVersion is the current private receipt schema.
	receiptSchemaVersion = 2
	// legacyReceiptSchemaVersion is the verified copy-only schema 1 receipt.
	legacyReceiptSchemaVersion = 1

	configJSONName  = "opencode.json"
	configJSONCName = "opencode.jsonc"

	// ownedInstructionPath is the copied AGENTS relative path registered in OpenCode configuration.
	ownedInstructionPath = "chameleon/harness/AGENTS.md"

	receiptNamespace = "native/opencode"
	backingNamespace = "native/opencode/applied"
	logicalPrefix    = "native/opencode/"

	ownedHarnessRoot = "chameleon/harness"
	ownedAgentsRoot  = "agents"
	ownedSkillsRoot  = "skills"
)

const (
	codeReceiptInvalid    = "opencode.receipt_invalid"
	codeReceiptMismatch   = "opencode.receipt_mismatch"
	codePathConflict      = "opencode.path_conflict"
	codeCollision         = "opencode.collision"
	codeOwnedMissing      = "opencode.owned_missing"
	codeOwnedModified     = "opencode.owned_modified"
	codeConfigAmbiguous   = "opencode.config_ambiguous"
	codeConfigInvalid     = "opencode.config_invalid"
	codeConfigUnsupported = "opencode.config_unsupported"
	codeConfigDrift       = "opencode.config_drift"
	codeSkillSourceShadow = "opencode.skill_source_warning"
	codeOverlap           = "opencode.overlap"
)

const (
	messageReceiptInvalid    = "OpenCode configuration ownership receipt is invalid or malformed."
	messageReceiptMismatch   = "OpenCode configuration ownership receipt does not match the selected source and target identity."
	messagePathConflict      = "Selected OpenCode configuration path has an unsupported type, link or case conflict."
	messageCollision         = "Selected OpenCode configuration contains unmanaged output that conflicts with managed output."
	messageOwnedMissing      = "Recorded OpenCode configuration output is missing."
	messageOwnedModified     = "Recorded OpenCode configuration output differs from its ownership receipt."
	messageConfigAmbiguous   = "Both opencode.json and opencode.jsonc exist in the selected OpenCode configuration root."
	messageConfigInvalid     = "Existing OpenCode configuration is not a well-formed JSONC object."
	messageConfigUnsupported = "Existing OpenCode configuration has an unsupported owned structure or duplicate owned identity."
	messageConfigDrift       = "Owned OpenCode configuration entry differs from its ownership receipt."
	messageSkillSourceShadow = "Additional OpenCode skill sources outside the selected configuration root were preserved without inspection and may shadow copied skills."
	messageOverlap           = "Selected OpenCode configuration root overlaps the harness or staging root."
)

const (
	fixReceiptInspect    = "Inspect or remove the recorded ownership receipt explicitly before retrying."
	fixPathConflict      = "Replace the conflicting path or link with a real directory or regular file and retry."
	fixCollision         = "Remove or reconcile the unmanaged output explicitly before retrying."
	fixRestoreOwned      = "Restore the recorded managed output or reconcile the changed path explicitly."
	fixConfigAmbiguous   = "Keep only one of opencode.json or opencode.jsonc in the selected OpenCode configuration root."
	fixConfigRepair      = "Repair the existing OpenCode configuration without losing unrelated settings."
	fixSkillSourceShadow = "Inspect or manage additional OpenCode skill sources explicitly when copied skills may be shadowed."
	fixOverlap           = "Select an OpenCode configuration root outside the harness and staging roots."
	fixOwnedModified     = "Restore the recorded managed output or reconcile the changed entry explicitly."
	fixConfigDrift       = "Restore the owned entry or reconcile the changed OpenCode configuration explicitly."
)

// logicalPath returns the stable logical diagnostic path for one selected-root-relative file or key identity.
func logicalPath(relative string) string {
	if relative == "" {
		return receiptNamespace
	}
	return logicalPrefix + relative
}

// ownershipReceiptPath resolves the single private receipt path for a source/target identity under the configured state folder.
func ownershipReceiptPath(state harness.Folder, identity string) harness.ResourcePath {
	return harness.ResolveResource(state, harness.RelativePath(receiptNamespace+"/"+identity+".json"))
}
