package rule

import "github.com/soulcodex/chameleon/internal/domain/harness"

const (
	manifestName = string(harness.ManifestFileName)

	deleteBaseActionCount = 2

	codeManifestInvalid    = "rule.manifest_invalid"
	codeManifestNotRegular = "rule.manifest_not_regular"
	codeTargetExists       = "rule.target_exists"
	codeTargetMissing      = "rule.target_missing"
	codeTargetNotRegular   = "rule.target_not_regular"
	codeAlreadyRegistered  = "rule.already_registered"
	codeNotRegistered      = "rule.not_registered"
	codePathCollision      = "rule.path_collision"
	codeScanPathInvalid    = "rule.scan_path_invalid"
	codeMarkdownOverLimit  = "markdown.over_line_limit"

	messageManifestInvalid    = "Existing manifest is not valid for rule source management."
	messageManifestNotRegular = "Existing manifest must be a regular file for rule membership updates."
	messageTargetExists       = "Rule source target already exists; add never adopts or overwrites existing content."
	messageTargetMissing      = "Registered rule source is missing at the resolved path."
	messageTargetNotRegular   = "Rule source target must be a regular file for deletion."
	messageAlreadyRegistered  = "Rule membership is already registered."
	messageNotRegistered      = "Rule source is not registered in locations.rules.entries."
	messagePathCollision      = "Rule path collides with an existing path differing only by case."
	messageScanPathInvalid    = "Selected rule source path cannot be represented as a relative concept entry."
	messageOverLineLimit      = "Resource has %d physical lines, exceeding the %d-line limit."

	fixManifestInvalid    = "Repair the existing manifest before managing rule sources."
	fixManifestNotRegular = "Move the manifest to a regular file before managing rule membership."
	fixTargetExists       = "Choose another rule name or path, or remove the conflicting file explicitly."
	fixTargetMissing      = "Restore the registered source, or use rules sync to reconcile missing membership."
	fixTargetNotRegular   = "Remove the non-regular target or link explicitly outside Chameleon."
	fixAlreadyRegistered  = "Choose another rule name or path, or remove the existing membership explicitly."
	fixNotRegistered      = "Register the source with rules sync or choose an existing registered rule."
	fixPathCollision      = "Use a distinct lower-case rule path without case collisions."
	fixScanPathInvalid    = "Rename the source to safe relative Markdown path segments or remove it from the selected subtree."
	fixOverLineLimit      = "Reduce the file to %d or fewer physical lines, or adjust markdown.max_lines or its exact-path override."
)
