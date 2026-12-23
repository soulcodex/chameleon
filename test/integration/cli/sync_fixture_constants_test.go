package cli_test

const (
	syncAgentOriginRel    = "team-agents/source/architect.md"
	syncWorkProfile       = "work"
	syncUnknownAdapter    = "other"
	syncSettingsRel       = "adapter-config/opencode/settings.jsonc"
	syncDeepRuleRel       = "guidance/ddd/deep.md"
	syncAgentStageRel     = "agents/architect.md"
	syncNativeConfigName  = "opencode.jsonc"
	syncProposedZero      = "Proposed (0)"
	syncCommittedZero     = "Committed (0)"
	syncChameleonName     = "chameleon"
	syncHarnessFolder     = "harness"
	syncNativeAgentsRel   = syncChameleonName + "/" + syncHarnessFolder + "/" + testAgentsFile
	syncNativeRouterRel   = syncChameleonName + "/" + syncHarnessFolder + "/" + testRouterFile
	syncNativeGuidance    = syncChameleonName + "/" + syncHarnessFolder + "/guidance/"
	syncAntiSlopRuleRel   = "guidance/anti-slop.md"
	syncAntiSlopLink      = "[guidance/anti-slop.md](guidance/anti-slop.md)"
	syncDeepRuleLink      = "[guidance/ddd/deep.md](guidance/ddd/deep.md)"
	syncNativeRootPrefix  = "Native copied harness root: "
	syncToolsFolder       = "tools"
	syncStageAdapter      = "opencode"
	syncXDGConfigDir      = ".config"
	syncLocalShareDir     = ".local"
	syncArchitectSentinel = "ARCHITECT_BODY_SENTINEL"
	syncHarnessDir        = "harness"
	syncWorkDir           = "work"
	syncHomeDir           = "home"
	syncRestrictedDir     = "restricted"
	syncBinaryName        = "chameleon-sync"
	syncStateFolder       = "state-root"
	syncDefaultState      = ".chameleon"
	syncStagingFolder     = "staging"
	syncStageRel          = syncStateFolder + "/" + syncStagingFolder + "/opencode"
	syncInitialExitFmt    = "initial sync exit=%d stdout=%q stderr=%q"
	syncReceiptName       = ".chameleon-staging.json"
	syncManifestHeader    = "# sync manifest comment\napi_version: chameleon.soulcodex.link/v1alpha\n"
	syncBaseMarkdown      = "markdown:\n  max_lines: 300\n"
	syncManifestRest      = `router:
  mode: file
locations:
  rules:
    folder: guidance
    entries:
      - path: anti-slop.md
      - path: ddd/deep.md
      - path: draft.md
  agents:
    folder: team-agents
    entries:
      - path: source/architect.md
      - path: draft.md
  adapters:
    folder: adapter-config
    entries:
      - id: opencode
        path: opencode/settings.jsonc
  skills:
    folder: skill-trees
    default_profile: work
    scopes:
      shared: {path: shared-root}
      work: {path: work-root}
      personal: {path: personal-root}
    profiles:
      work: {scopes: [shared, work]}
      personal: {scopes: [shared, personal]}
    entries:
      - id: shared-tool
        scope: shared
        enabled: true
        source: {type: local, path: shared-tool}
      - id: shared-common
        scope: shared
        enabled: true
        source: {type: local, path: shared-common}
      - id: work-only
        scope: work
        enabled: true
        source: {type: local, path: work-only}
      - id: personal-only
        scope: personal
        enabled: true
        source: {type: local, path: personal-only}
      - id: disabled-local
        scope: shared
        enabled: false
        source: {type: local, path: disabled-local}
  state:
    folder: state-root
mcp:
  servers:
    - id: local-tool
      transport: stdio
      enabled: false
      command: [/bin/sh, -c, "echo fixture"]
      cwd: tools
      environment:
        PROBE_TOKEN: {env: PROBE_TOKEN, prefix: "Bearer "}
        LOG_LEVEL: {literal: info}
    - id: remote-tool
      transport: streamable-http
      enabled: false
      url: https://example.invalid/mcp
      headers:
        X-Trace: {env: TRACE_ENV}
      auth:
        mode: headers
        headers:
          Authorization: {env: AUTH_TOKEN, prefix: "Bearer "}
`
	syncSettingsJSONC = `{
  // preserve adapter settings comment
  "$schema": "https://opencode.ai/config.json",
  "agents": {
    "architect": {
      "mode": "subagent",
      "model": "example/chat#high",
      "permissions": [
        { "action": "shell", "resource": "*", "effect": "deny" },
        { "action": "edit", "resource": "*", "effect": "deny" },
      ],
    },
  },
}
`
	syncAgentSource = `---
type: Agent
id: architect
description: Architect role description
status: stable
---
ARCHITECT_BODY_SENTINEL
`
	syncDraftAgentSource = `---
type: Agent
id: draft-agent
description: Draft agent description
status: draft
---
DRAFT_AGENT_BODY_SENTINEL
`
	syncRuleSource = `---
type: Guidance
status: stable
description: Avoid slop
x-chameleon-when: [Writing prose]
x-chameleon-unless: []
---
ANTI_SLOP_BODY_SENTINEL
`
	syncDeepRuleSource = `---
type: Guidance
status: stable
description: Deep Go guidance
x-chameleon-when: [Editing Go packages]
x-chameleon-unless: [Reading]
---
DEEP_RULE_BODY_SENTINEL
`
	syncDraftRuleSource = `---
type: Guidance
status: draft
description: Draft rule
x-chameleon-when:
  - Later
x-chameleon-unless: []
---
DRAFT_RULE_BODY_SENTINEL
`
	syncSkillMD         = "---\nname: Shared Common\ndescription: Shared common fixture\n---\n# Shared Common\n"
	syncToolMD          = "---\nname: Shared Tool\ndescription: Shared tool fixture\n---\n# Shared Tool\n"
	syncWorkMD          = "---\nname: Work Only\ndescription: Work fixture\n---\n# Work Only\n"
	syncPersonalMD      = "---\nname: Personal Only\ndescription: Personal fixture\n---\n# Personal Only\n"
	syncDisabledMD      = "---\nname: Disabled Local\ndescription: Disabled fixture\n---\n# Disabled Local\n"
	syncScriptBody      = "#!/bin/sh\necho staged-safe\n"
	syncHiddenNote      = ".hidden/note.txt"
	syncHiddenBody      = "hidden\n"
	syncAliasTarget     = "../SKILL.md"
	syncPrefixSentinel  = "SYNC_OUTSIDE_PREFIX_SENTINEL"
	syncSuffixSentinel  = "SYNC_OUTSIDE_SUFFIX_SENTINEL"
	syncInstalledConfig = "INSTALLED_OPENCODE_CONFIG_SENTINEL\n"
	syncInstalledAgents = "INSTALLED_GLOBAL_AGENTS_SENTINEL\n"
	syncExpandedToken   = "SYNC_EXPANDED_TOKEN_SENTINEL"
	syncProbeEnv        = "PROBE_TOKEN=" + syncExpandedToken
	syncTraceEnv        = "TRACE_ENV=" + syncExpandedToken
	syncAuthEnv         = "AUTH_TOKEN=" + syncExpandedToken
)
