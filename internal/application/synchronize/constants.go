package synchronize

import "github.com/soulcodex/chameleon/internal/domain/harness"

const (
	manifestName = string(harness.ManifestFileName)

	codeManifestInvalid    = "sync.manifest_invalid"
	codeManifestNotRegular = "sync.manifest_not_regular"
	codeLockNotRegular     = "sync.lock_not_regular"
	codePathCollision      = "sync.path_collision"
	codeSkillMissing       = "sync.skill_payload_missing"
	codeSkillIncomplete    = "sync.skill_incomplete"
	codeStageNotDirectory  = "sync.stage_not_directory"
	codeStageReceipt       = "sync.stage_receipt"
	codeStageUnknownData   = "sync.stage_unknown_data"
	codeStageChanged       = "sync.stage_changed"
	codeStageCollision     = "sync.stage_collision"

	messageManifestInvalid    = "Existing manifest is not valid for native synchronization."
	messageManifestNotRegular = "Existing manifest must be a regular file for native synchronization."
	messageLockNotRegular     = "Existing skills lock must be a regular file for native synchronization."
	messagePathCollision      = "Declared source paths contain a case-insensitive collision."
	messageSkillMissing       = "Selected skill payload is missing and cannot be staged offline."
	messageSkillIncomplete    = "Selected skill declaration lacks current immutable lock and resource evidence."
	messageStageNotDirectory  = "Existing staging path component must be a real directory."
	messageStageReceipt       = "Stage ownership receipt is missing, invalid or does not match owned output."
	messageStageUnknownData   = "Stage contains unknown or unowned data that must remain protected."
	messageStageChanged       = "Stage output differs from its recorded ownership digest."
	messageStageCollision     = "Stage output path collides with an owned or desired path."

	fixManifestInvalid    = "Repair the manifest before retrying native synchronization."
	fixManifestNotRegular = "Replace the manifest path with a regular file or select another root."
	fixLockNotRegular     = "Replace the skills lock path with a regular file or repair the lock explicitly."
	fixPathCollision      = "Use distinct lower-case declared source paths without case collisions."
	fixSkillMissing       = "Restore the selected local payload, or install the locked remote payload explicitly."
	fixSkillIncomplete    = "Repair the selected declaration, immutable lock entry and current payload before syncing."
	fixStageNotDirectory  = "Replace the conflicting stage path component or remove the conflicting output explicitly."
	fixStageReceipt       = "Restore or remove the owned staging output explicitly; synchronization never adopts unknown output."
	fixStageUnknownData   = "Remove unknown staged data explicitly before retrying synchronization."
	fixStageChanged       = "Restore the recorded owned output or remove the altered staging output explicitly."
	fixStageCollision     = "Use non-colliding owned paths and remove any conflicting staged data explicitly."
)
