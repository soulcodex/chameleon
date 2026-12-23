package agent

import "github.com/soulcodex/chameleon/internal/domain/harness"

const (
	manifestName = string(harness.ManifestFileName)

	addBaseActionCount = 2

	codeManifestInvalid    = "agent.manifest_invalid"
	codeManifestNotRegular = "agent.manifest_not_regular"
	codeTargetExists       = "agent.target_exists"
	codeTargetMissing      = "agent.target_missing"
	codeTargetNotRegular   = "agent.target_not_regular"
	codeAlreadyRegistered  = "agent.already_registered"
	codeNotRegistered      = "agent.not_registered"
	codePathCollision      = "agent.path_collision"
	codeScanPathInvalid    = "agent.scan_path_invalid"
	codeDuplicateID        = "agent.duplicate_id"

	messageManifestInvalid    = "Existing manifest is not valid for agent source management."
	messageManifestNotRegular = "Existing manifest must be a regular file for agent membership updates."
	messageTargetExists       = "Agent source target already exists; add never adopts or overwrites existing content."
	messageTargetMissing      = "Registered agent source is missing at the resolved path."
	messageTargetNotRegular   = "Agent source target must be a regular file for deletion."
	messageAlreadyRegistered  = "Agent membership is already registered."
	messageNotRegistered      = "No registered agent source declares this canonical id."
	messagePathCollision      = "Agent path collides with an existing path differing only by case."
	messageScanPathInvalid    = "Agent source path cannot be represented as a relative concept entry."
	messageDuplicateID        = "Declared agent id is used by more than one agent source."
	messageScannedDuplicateID = "Agent id is already declared by a discovered agent source."

	fixManifestInvalid    = "Repair the existing manifest before managing agent sources."
	fixManifestNotRegular = "Move the manifest to a regular file before managing agent membership."
	fixTargetExists       = "Choose another agent id or remove the conflicting file explicitly."
	fixTargetMissing      = "Restore the registered source, or use agent sync to reconcile missing membership."
	fixTargetNotRegular   = "Remove the non-regular target or link explicitly outside Chameleon."
	fixAlreadyRegistered  = "Remove the existing agent membership explicitly or choose another id."
	fixNotRegistered      = "Register the source with agent sync or choose an existing registered agent id."
	fixPathCollision      = "Use a distinct lower-case agent path without case collisions."
	fixScanPathInvalid    = "Rename the source to safe relative Markdown path segments or remove it from the configured folder."
	fixDuplicateID        = "Keep each declared agent id unique within the managed agent scope."
	fixScannedDuplicateID = "Choose a distinct agent id or remove the unregistered source explicitly."
)
