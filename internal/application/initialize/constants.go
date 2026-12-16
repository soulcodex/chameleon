package initialize

import "github.com/soulcodex/chameleon/internal/domain/harness"

const (
	manifestName  = string(harness.ManifestFileName)
	lockName      = "chameleon.skills.lock.json"
	agentsName    = "AGENTS.md"
	routerName    = "ROUTER.md"
	gitignoreName = ".gitignore"

	codeManifestExists    = "init.manifest_exists"
	codeManifestInvalid   = "init.manifest_invalid"
	codeLockExists        = "init.lock_exists"
	codeTargetNotRegular  = "init.target_not_regular"
	codeMarkersMalformed  = "init.markers_malformed"
	codeRouterUnmanaged   = "init.router_unmanaged"
	codeRouterModified    = "init.router_modified"
	codeRouterMissing     = "init.router_missing"
	codeMarkdownOverLimit = "markdown.over_line_limit"

	messageManifestExists   = "Existing manifest conflicts with init. Init never overwrites chameleon.yaml."
	messageManifestInvalid  = "Existing manifest is not valid for routing updates."
	messageLockExists       = "Existing skills lock conflicts with init. Init writes only a fresh empty lock."
	messageTargetNotRegular = "Existing mutation target must be a regular file."
	messageMarkersMalformed = "AGENTS routing markers are malformed or incomplete."
	messageRouterUnmanaged  = "Existing ROUTER.md has no proven ownership by the managed AGENTS section."
	messageRouterModified   = "ROUTER.md no longer matches the generated digest recorded in AGENTS.md."
	messageInlineModified   = "Inline routing table in AGENTS.md no longer matches its recorded digest."
	messageRouterMissing    = "AGENTS.md records a managed ROUTER.md that is missing."
	messageOverLineLimit    = "Resource has %d physical lines, exceeding the %d-line limit."

	fixManifestExists   = "Choose a new directory, or remove the existing manifest explicitly outside init."
	fixManifestInvalid  = "Repair the existing manifest before updating derived routing."
	fixLockExists       = "Remove or reconcile the existing lock explicitly before initializing."
	fixTargetNotRegular = "Replace the path with a regular file or move it outside the harness."
	fixMarkersMalformed = "Repair or remove the malformed managed AGENTS routing markers before retrying."
	fixRouterUnmanaged  = "Move or delete the unmanaged ROUTER.md explicitly before generating routing."
	fixRouterModified   = "Restore the unchanged generated router or reconcile its ownership explicitly."
	fixInlineModified   = "Restore the unchanged generated inline routing table or reconcile its ownership explicitly."
	fixRouterMissing    = "Restore the owned router or reconcile the managed AGENTS section explicitly."
	fixOverLineLimit    = "Reduce the file to %d or fewer physical lines, or adjust markdown.max_lines or its exact-path override."
)
