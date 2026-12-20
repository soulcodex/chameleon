package cli_test

const (
	m1BinaryName       = "chameleon-m1"
	m1BaseWorkDir      = "work"
	m1RestrictedDir    = "restricted"
	m1HomeDir          = "home"
	m1CAFileName       = "fixture-ca.pem"
	m1ProcessScript    = "process-sentinel.sh"
	m1ProcessMarker    = "PROCESS_LAUNCHED_SENTINEL"
	m1ProcessScriptFmt = "#!/bin/sh\nprintf launched > %q\nexit 99\n"
	m1TokenEnv         = "M1_GITHUB_TOKEN"
	m1TokenValue       = "M1_SYNTHETIC_TOKEN_VALUE"
	m1Authorization    = "Authorization"
	m1BearerPrefix     = "Bearer "
	m1APIHost          = "api.github.com"
	m1FixedAddress     = "127.0.0.1:443"
	m1GitHubOwner      = "acme"
	m1GitHubRepo       = "skills"
	m1DefaultBranch    = "main"
	m1DefaultRef       = "refs/heads/main"
	m1RepoURL          = "https://github.com/acme/skills.git"
	m1RepoSource       = "acme/skills"
	m1RepoPrefix       = "/repos/" + m1GitHubOwner + "/" + m1GitHubRepo
	m1RefPath          = m1RepoPrefix + "/git/ref/heads/" + m1DefaultBranch
	m1CommitPrefix     = m1RepoPrefix + "/git/commits/"
	m1TreePrefix       = m1RepoPrefix + "/git/trees/"
	m1BlobPrefix       = m1RepoPrefix + "/git/blobs/"
	m1CommitA          = "1111111111111111111111111111111111111111"
	m1CommitB          = "2222222222222222222222222222222222222222"
	m1TreeA            = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	m1TreeB            = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	m1RemoteSkillID    = "remote-herald"
	m1RemoteSkillDir   = "skills/" + m1RemoteSkillID
	m1RemoteTargetRel  = "skills/shared/" + m1RemoteSkillID
	m1RemoteSkillABody = "---\nname: remote-herald\ndescription: M1 remote fixture A\n---\n" +
		"# Remote A\nM1_REMOTE_A_SENTINEL\n"
	m1RemoteSkillBBody = "---\nname: remote-herald\ndescription: M1 remote fixture B\n---\n" +
		"# Remote B\nM1_REMOTE_B_SENTINEL\n"
	m1RemoteDataA       = "remote payload A\n"
	m1RemoteDataB       = "remote payload B\n"
	m1RemoteDataRel     = "data.txt"
	m1RemoteLegacyRel   = "legacy.txt"
	m1RemoteLegacy      = "legacy A payload\n"
	m1RemoteToolRel     = "bin/tool.sh"
	m1RemoteAssetRel    = "assets/data.bin"
	m1RemoteBinary      = "\x00\x01\xff\n"
	m1ImportedID        = "imported-helper"
	m1ImportedCanonical = "skills/work/" + m1ImportedID
	m1ImportedDataRel   = "data.txt"
	m1ImportedAssetRel  = "assets/data.bin"
	m1ExternalParent    = "external"
	m1ImportedBody      = "---\nname: imported-helper\ndescription: M1 imported fixture\n---\n" +
		"# Imported original\nM1_IMPORTED_ORIGINAL_SENTINEL\n"
	m1ImportedEdited = "---\nname: imported-helper\ndescription: M1 imported fixture\n---\n" +
		"# Imported edited\nM1_IMPORTED_EDITED_SENTINEL\n"
	m1ImportedData      = "imported data original\n"
	m1ImportedBinary    = "\x00\x01\xff\n"
	m1ImportedHiddenRel = ".hidden/note.txt"
	m1ImportedHidden    = "hidden imported resource\n"
	m1ImportedScriptRel = "bin/run.sh"
	m1SharedScope       = "shared"
	m1WorkScope         = "work"
	m1PersonalScope     = "personal"
	m1WorkProfile       = "work"
	m1PersonalProfile   = "personal"
	m1ScopeFlag         = "--scope"
	m1ScopesFlag        = "--scopes"
	m1ProfileFlag       = "--profile"
	m1ConfigDirFlag     = "--config-dir"
	m1ApplyFlag         = "--apply"
	m1SkillFlag         = "--skill"
	m1TokenEnvFlag      = "--token-env"
	m1FileFlag          = "--file"
	m1LockedFlag        = "--locked"
	m1RulesCommand      = "rules"
	m1AgentCommand      = "agent"
	m1AgentAddCommand   = "add"
	m1ImportCommand     = "import"
	m1InstallCommand    = "install"
	m1UpdateCommand     = "update"
	m1CheckUpdates      = "check-updates"
	m1ListCommand       = "list"
	m1RuleID            = "go"
	m1RuleDir           = "ddd"
	m1RuleDraftRel      = "rules/ddd/go.md"
	m1RuleMember        = "ddd/go.md"
	m1RuleLink          = "[rules/ddd/go.md](rules/ddd/go.md)"
	m1RuleSource        = "---\ntype: Guidance\nstatus: stable\ndescription: M1 active guidance\n" +
		"x-chameleon-when: [M1 editing]\nx-chameleon-unless: []\n---\nM1_RULE_BODY_SENTINEL\n"
	m1AgentID             = "reviewer"
	m1AgentRel            = "agents/reviewer.md"
	m1AgentMember         = "reviewer.md"
	m1AgentAuthoredRel    = "agents/roles/reviewer.md"
	m1AgentAuthoredMember = "roles/reviewer.md"
	m1AgentSource         = "---\ntype: Agent\nid: reviewer\ndescription: M1 reviewer role\nstatus: stable\n---\n" +
		"M1_AGENT_BODY_SENTINEL\n"
	m1McpID       = "sentinel-mcp"
	m1McpImport   = "imports/stdio.yaml"
	m1McpLiteral  = "m1-safe"
	m1McpTemplate = "transport: stdio\nenabled: true\ncommand: [%q, \"--mcp\"]\ncwd: .\n" +
		"environment:\n  SAFE_LEVEL: {literal: %s}\n"
	m1StageRel              = ".chameleon/staging/opencode"
	m1StageConfigRel        = m1StageRel + "/opencode.jsonc"
	m1StageAgentRel         = m1StageRel + "/agents/reviewer.md"
	m1StageRuleRel          = m1StageRel + "/chameleon/harness/rules/ddd/go.md"
	m1StageRemoteSkill      = m1StageRel + "/skills/" + m1RemoteSkillID
	m1StageImportedSkill    = m1StageRel + "/skills/" + m1ImportedID
	m1StageInstructionsRel  = m1StageRel + "/chameleon/harness/AGENTS.md"
	m1TargetWorkRel         = "target-work"
	m1TargetRemoteRel       = "skills/" + m1RemoteSkillID
	m1TargetImportedRel     = "skills/" + m1ImportedID
	m1TargetAgentRel        = "agents/reviewer.md"
	m1TargetRuleRel         = "chameleon/harness/rules/ddd/go.md"
	m1TargetConfigRel       = "opencode.jsonc"
	m1TargetInstructionsRel = "chameleon/harness/AGENTS.md"
	m1TargetRouterRel       = "chameleon/harness/ROUTER.md"
	m1UnrelatedFileRel      = "unrelated.txt"
	m1UnrelatedFile         = "M1_UNRELATED_FILE_SENTINEL\n"
	m1UnrelatedAgentRel     = "agents/unrelated.md"
	m1UnrelatedAgent        = "M1_UNRELATED_AGENT_SENTINEL\n"
	m1UnrelatedSkillRel     = "skills/unrelated/SKILL.md"
	m1UnrelatedSkill        = "---\nname: unrelated\ndescription: Unrelated target fixture\n---\n" +
		"# Unrelated\nM1_UNRELATED_SKILL_SENTINEL\n"
	m1UnrelatedFileMode  = 0o640
	m1UnrelatedAgentMode = 0o600
	m1UnrelatedSkillMode = 0o644
	m1DriftCode          = "lock.content_drift"
	m1UpdateAvailable    = "available"
	m1ApplyNotice        = "OpenCode may reload changed settings"
	m1StatusCurrent      = "current"
	m1SourceLocal        = "local"
	m1DefaultProfile     = "default"
	m1ShareDir           = "share"
	m1CacheDir           = ".cache"
	m1StateDir           = "state"
)

type m1RenderedConfig struct {
	Instructions []string `json:"instructions"`
	MCP          struct {
		Servers map[string]m1RenderedServer `json:"servers"`
	} `json:"mcp"`
}

type m1RenderedServer struct {
	Type     string   `json:"type"`
	Command  []string `json:"command"`
	Cwd      string   `json:"cwd"`
	Disabled bool     `json:"disabled"`
}

type m1LockDocument struct {
	SchemaVersion int           `json:"schema_version"`
	Entries       []m1LockEntry `json:"entries"`
}

type m1LockEntry struct {
	Scope             string       `json:"scope"`
	ID                string       `json:"id"`
	DeclarationSHA256 string       `json:"declaration_sha256"`
	ContentSHA256     string       `json:"content_sha256"`
	Destination       string       `json:"destination"`
	Source            m1LockSource `json:"source"`
}

type m1LockSource struct {
	Type           string `json:"type"`
	Path           string `json:"path"`
	Repository     string `json:"repository"`
	SkillPath      string `json:"skill_path"`
	RequestedRef   string `json:"requested_ref"`
	ResolvedCommit string `json:"resolved_commit"`
}

type m1UpdateItem struct {
	Scope     string `json:"scope"`
	ID        string `json:"id"`
	Source    string `json:"source"`
	Current   string `json:"current"`
	Candidate string `json:"candidate"`
	Status    string `json:"status"`
}

type m1UpdateStatus struct {
	Items []m1UpdateItem `json:"items"`
}

type m1SkillListEntry struct {
	Scope   string `json:"scope"`
	ID      string `json:"id"`
	Enabled bool   `json:"enabled"`
	Status  string `json:"status"`
	Drift   bool   `json:"drift"`
}

type m1SkillListReport struct {
	Entries  []m1SkillListEntry `json:"entries"`
	Errors   []map[string]any   `json:"errors"`
	Warnings []map[string]any   `json:"warnings"`
}
