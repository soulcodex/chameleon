package skill

import (
	"errors"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	manifestName = string(harness.ManifestFileName)
	lockName     = string(harness.LockFileName)

	codeManifestInvalid    = "skill.manifest_invalid"
	codeManifestNotRegular = "skill.manifest_not_regular"
	codeScopeExists        = "skill.scope_exists"
	codeScopeMissing       = "skill.scope_missing"
	codeScopeReferenced    = "skill.scope_referenced"
	codeScopeReference     = "skill.scope_reference"
	codeProfileExists      = "skill.profile_exists"
	codeProfileMissing     = "skill.profile_missing"
	codeProfileScopeDup    = "skill.profile_scope_duplicate"
	codeDefaultProfile     = "skill.default_profile_delete"
	codeDuplicateEntry     = "skill.duplicate_entry"
	codeEntryMissing       = "skill.entry_missing"

	messageManifestInvalid = "Existing manifest is not valid for skill intent management."
	messageManifestRegular = "Existing manifest must be a regular file for skill intent updates."
	messageScopeExists     = "Skill scope id is already declared."
	messageScopeMissing    = "Skill scope id is not declared."
	messageScopeReferenced = "Skill scope is referenced by a profile or skill declaration and cannot be deleted."
	messageScopeReference  = "Skill profile references an undeclared scope."
	messageProfileExists   = "Skill profile id is already declared."
	messageProfileMissing  = "Skill profile id is not declared."
	messageProfileScopeDup = "Skill profile scopes must be distinct."
	messageDefaultProfile  = "Default skill profile cannot be deleted while it remains selected."
	messageDuplicateEntry  = "Skill declaration already exists for this scope and id."
	messageEntryMissing    = "Selected skill scope and id declaration was not found."

	fixManifestInvalid = "Repair the existing manifest before managing skill intent."
	fixManifestRegular = "Move the manifest to a regular file before managing skill intent."
	fixScopeExists     = "Choose another scope id or edit the existing scope explicitly."
	fixScopeMissing    = "Use list to inspect declared skill scope ids."
	fixScopeReferenced = "Remove profile and declaration references before deleting the scope."
	fixScopeReference  = "Declare the scope under locations.skills.scopes before adding the profile."
	fixProfileExists   = "Choose another profile id or edit the existing profile explicitly."
	fixProfileMissing  = "Use list to inspect declared skill profile ids."
	fixProfileScopeDup = "Pass each declared scope once in --scopes."
	fixDefaultProfile  = "Change locations.skills.default_profile explicitly before deleting this profile."
	fixDuplicateEntry  = "Choose another skill id or edit the existing declaration explicitly."
	fixEntryMissing    = "Use skill list to inspect declared skill identities."
	fixLockNotRegular  = "Replace the lock path with a regular file or remove it explicitly."
)

var (
	// ErrScopeID reports an invalid portable scope identifier.
	ErrScopeID = errors.New("scope id must be a lower-case portable identifier")
	// ErrSkillID reports an invalid portable skill declaration identifier.
	ErrSkillID = errors.New("skill id must be a lower-case portable identifier")
	// ErrProfileID reports an invalid portable profile identifier.
	ErrProfileID = errors.New("skill profile id must be a lower-case portable identifier")
	// ErrScopePath reports an invalid contained scope path.
	ErrScopePath = errors.New("scope path must be a safe relative path")
	// ErrSkillPath reports an invalid contained local skill source path.
	ErrSkillPath = errors.New("skill source path must be a safe relative path")
	// ErrDestination reports an invalid contained skill destination path.
	ErrDestination = errors.New("skill destination must be a safe relative path")
	// ErrProfileScopes reports an invalid scope list argument.
	ErrProfileScopes = errors.New("profile scopes must be comma-separated lower-case portable identifiers")

	errManifestUnchanged = errors.New("skill manifest editor produced no change for a requested edit")
)
