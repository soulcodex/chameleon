package skill

import "errors"

const (
	maxSelectedPayloadBytes int64 = 25 * 1024 * 1024
	maxSelectedPayloadFiles       = 1000
	skillMDName                   = "SKILL.md"
	restoreKeyParts               = 2

	codeInstallScopeMissing     = "skill.scope_reference"
	codeInstallSelectionEmpty   = "skill.install_selection_empty"
	codeInstallSelectionAmb     = "skill.install_selection_ambiguous"
	codeInstallSelectionUnknown = "skill.install_selection_unknown"
	codeInstallIDInvalid        = "skill.install_id_invalid"
	codeInstallIDCollision      = "skill.install_id_collision"
	codeInstallDestination      = "skill.destination_collision"
	codeInstallPayloadKind      = "skill.resource_special"
	codeInstallPayloadPath      = "skill.resource_path"
	codeInstallPayloadDigest    = "skill.payload_invalid"
	codeInstallPayloadLimit     = "skill.payload_limit"
	codeInstallTargetExists     = "skill.install_target_exists"
	codeInstallTargetCollision  = "skill.install_target_collision"
	codeOwnershipRootMismatch   = "ownership.root_mismatch"
	codeOwnershipMismatch       = "skill.ownership_mismatch"
	codeRestoreSelection        = "skill.restore_selection"
	codeRestoreNotRemote        = "skill.restore_not_remote"
	codeRestoreCommit           = "skill.restore_commit_mismatch"
	codeRestoreContent          = "skill.restore_content_mismatch"
	codeRestoreChanged          = "skill.restore_changed_payload"
	codeRestoreExtra            = "skill.restore_extra_payload"
	codeRestoreOwnership        = "skill.restore_ownership_required"

	messageInstallScopeMissing = "Skill install requires a scope declared under locations.skills.scopes."
	messageSelectionEmpty      = "No regular root or nested SKILL.md candidate was found in the repository revision."
	messageSelectionAmbiguous  = "Multiple skills were discovered; select explicit --skill paths or --all. Candidates: %s."
	messageSelectionUnknown    = "Requested skill path %q is not a discovered repository skill directory."
	messageInstallIDInvalid    = "Inferred skill identifier from the repository directory is not a portable identifier."
	messageInstallIDCollision  = "Selected skills do not have unambiguous portable identifiers."
	messageDestinationConflict = "Skill destinations collide with each other or an existing declaration."
	messagePayloadKind         = "Selected remote skill payload contains a symbolic link, gitlink or unsupported file kind."
	messagePayloadPath         = "Selected remote skill payload contains an unsafe resource path."
	messagePayloadDigest       = "Selected remote skill payload could not be validated or hashed."
	messagePayloadLimit        = "Selected remote skill payload exceeds the %d-byte or %d-file acquisition ceiling."
	messageInstallTarget       = "Fresh skill install requires an absent canonical payload; unknown existing files conflict."
	messageInstallTargetCase   = "Existing target directories collide by case with the planned payload paths."
	messageOwnershipRoot       = "Skills ownership receipt is bound to a different selected harness root."
	messageOwnershipMismatch   = "Skills ownership receipt does not match the current declaration, lock entry and target."
	messageRestoreSelection    = "Locked restore selection matched no declared remote skill entry."
	messageRestoreNotRemote    = "Locked restore selection names a local skill declaration without remote lock evidence."
	messageRestoreCommit       = "Resolved commit does not match the immutable locked revision."
	messageRestoreContent      = "Restored skill payload does not match the locked content digest."
	messageRestoreChanged      = "Existing installed skill payload file was changed."
	messageRestoreExtra        = "Existing target contains an extra file not present in the locked payload."
	messageRestoreOwnership    = "Partial payload restoration requires matching unchanged same-target ownership."

	fixInstallScopeMissing = "Declare the skill scope explicitly before installing remote skills."
	fixSelection           = "Pass one or more exact --skill repository directory paths, or --all."
	fixInstallID           = "Pass --id with a portable identifier for one selected skill, or select a repository directory with a portable basename."
	fixDestination         = "Choose disjoint canonical destinations without case collisions."
	fixPayloadKind         = "Remove unsupported links or file kinds from the selected skill tree."
	fixPayloadPath         = "Rename unsafe resources inside the selected skill tree before installing."
	fixPayloadDigest       = "Restore or replace the acquired skill payload before retrying."
	fixPayloadLimit        = "Select a smaller skill tree within the documented acquisition limits."
	fixInstallTarget       = "Move or remove unknown existing files explicitly before installing."
	fixInstallTargetCase   = "Rename or remove the case-colliding target directory explicitly."
	fixOwnership           = "Restore the matching derived ownership receipt or select a different target explicitly."
	fixRestoreSelection    = "Declare and lock the remote skill explicitly, or pass an existing scope/id or --scope."
	fixRestoreCommit       = "Restore the recorded immutable commit object and retry without resolving a newer branch."
	fixRestoreContent      = "Inspect the locked source revision; do not overwrite local edits or resolve latest."
	fixRestoreExtra        = "Remove unknown extra files explicitly before restoring the locked payload."
	fixRestoreChanged      = "Restore the locked payload explicitly only after preserving any intended local edits."
	fixRestoreOwnership    = "Restore the full payload from a wholly absent target or repair ownership explicitly."
)

var (
	// ErrInstallSelection reports mutually exclusive install selection flags.
	ErrInstallSelection = errors.New("--skill and --all cannot be combined")
	// ErrInstallSingle reports flags that only apply to one selected skill.
	ErrInstallSingle = errors.New("--id and --destination require a single selected skill")
	// ErrRepositoryPath reports an invalid remote repository skill path.
	ErrRepositoryPath = errors.New("skill path must be dot or a safe repository-relative path")
	// ErrTokenEnv reports an invalid token environment variable name.
	ErrTokenEnv = errors.New("token_env must be an environment variable name")
	// ErrRestoreSelection reports an incompatible locked restore selection pair.
	ErrRestoreSelection = errors.New("locked restore selection is invalid")
	// ErrDuplicateSkillSelection reports a repeated --skill path.
	ErrDuplicateSkillSelection = errors.New("--skill paths must be distinct")
)
