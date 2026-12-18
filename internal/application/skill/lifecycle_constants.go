package skill

import "errors"

const (
	maxImportPathSegments = 32

	codeUpdateSelection = "skill.update_selection"
	codeUpdateBlocked   = "skill.update_blocked"
	codeUpdateTarget    = "skill.update_target"

	codeImportIDInvalid = "skill.import_id_invalid"
	codeImportTarget    = "skill.import_target_exists"

	codeRemoveSelection = "skill.remove_selection"
	codeRemoveBlocked   = "skill.remove_blocked"

	codeRecoverSelection = "skill.recover_selection"
	codeRecoverTarget    = "skill.recover_target"
	codeRecoverSource    = "skill.recover_source_mismatch"
	codeRecoverSelector  = "skill.recover_selector_mismatch"
	codeRecoverMismatch  = "skill.recover_payload_mismatch"
	codeRecoverLock      = "skill.recover_lock_conflict"
	codeRecoverPayload   = "skill.recover_payload_invalid"

	messageUpdateSelection  = "Skill update selection matched no declared skill entry."
	messageUpdateBlocked    = "Selected skill current state is blocked from update."
	messageUpdateTarget     = "Skill update payload conflicts with existing target paths or differs only by case."
	messageImportIDInvalid  = "Inferred skill identifier from the import path is not a portable identifier."
	messageImportScope      = "Skill import requires a scope declared under locations.skills.scopes."
	messageImportTarget     = "Skill import canonical source target already exists."
	messageImportLimit      = "Selected skill payload exceeds the %d-byte, %d-file or %d-segment import ceiling."
	messageRemoveSelection  = "Skill remove selection matched no declared skill entry."
	messageRemoveBlocked    = "Remote skill removal requires matching current declaration, lock, ownership receipt and unchanged installed payload."
	messageRecoverSelection = "Metadata recovery selection matched no declared skill entry."
	messageRecoverTarget    = "Metadata recovery requires an existing declared remote skill entry."
	messageRecoverSource    = "Recovery candidate source must match the declared remote repository."
	messageRecoverSelector  = "Recovery candidate revision does not match the declared exact selector."
	messageRecoverMismatch  = "Installed skill payload does not exactly match the recovery candidate bytes and modes."
	messageRecoverLock      = "Existing selected lock record conflicts with the current declaration or verified payload."
	messageRecoverPayload   = "Recovery candidate skill payload could not be validated."

	fixUpdateSelection  = "Pass an existing <scope/id>, --scope, or --all."
	fixUpdateBlocked    = "Repair or restore the selected skill state explicitly before updating."
	fixUpdateTarget     = "Restore the current installed payload or remove conflicting target entries explicitly before updating."
	fixImportID         = "Pass --id with a portable identifier for the imported skill directory."
	fixImportScope      = "Declare the skill scope explicitly before importing a local skill."
	fixImportTarget     = "Choose another --id or remove the existing target explicitly before importing."
	fixImportLimit      = "Select a smaller skill directory within the documented import limits."
	fixRemoveSelection  = "Pass an existing declared skill <scope/id>."
	fixRemoveBlocked    = "Restore matching immutable lock and ownership evidence or keep the existing target explicitly before removing."
	fixRecoverSelection = "Pass an existing declared skill <scope/id>."
	fixRecoverTarget    = "Use skill recover-metadata only for an existing git source declaration."
	fixRecoverSource    = "Pass --source with the repository declared for this skill."
	fixRecoverSelector  = "Use the declared commit or tag selector, or change the declaration explicitly first."
	fixRecoverMismatch  = "Restore the installed payload to the candidate revision or pass the matching candidate ref before recovering metadata."
	fixRecoverLock      = "Inspect or repair the existing lock explicitly instead of replacing its pin through recovery."
	fixRecoverPayload   = "Pass a candidate ref containing one complete valid skill payload."
)

var (
	// ErrUpdateSelection reports incompatible or malformed update selection flags.
	ErrUpdateSelection = errors.New("skill update selection is invalid")
	// ErrSkillKey reports a missing or malformed <scope/id> skill key.
	ErrSkillKey = errors.New("skill selection key must be <scope>/<id>")
	// ErrImportPath reports a missing import source path.
	ErrImportPath = errors.New("skill import requires --path with an existing directory")
	// ErrRecoverRequest reports missing metadata recovery arguments.
	ErrRecoverRequest = errors.New("skill metadata recovery requires <scope/id> and --source <repo>")
)
