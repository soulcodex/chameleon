# Manifest, locations and schema publication

## Manifest contract

chameleon.yaml is the sole authoring manifest. The schema discriminator is
api_version: chameleon.soulcodex.link/v1alpha. This identifier does not
provision a hostname or select a remote validator. CLI SemVer 0.1.0, lock schema
1, OKF 0.3 and JSON Schema2020-12 are independent versions.

Accepted initial shape, using the planned first-release schema ref:

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/v0.1.0/schemas/chameleon.schema.json
api_version: chameleon.soulcodex.link/v1alpha
markdown:
  max_lines: 300
router:
  mode: file
locations:
  rules:
    folder: rules
    entries:
      - path: anti-slop.md
      - path: ddd/go.md
  agents:
    folder: agents
    entries:
      - path: architect.md
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
    profiles:
      default: {scopes: [shared]}
    entries: []
  adapters:
    folder: adapters
    entries:
      - id: opencode
        path: opencode/settings.jsonc
  state:
    folder: .chameleon
mcp:
  servers: {}
```

This shape defines field/reference bases, not an init payload containing missing
files. Init writes empty rule/agent/adapter entries, shared/default skill intent
and an empty generated lock. It omits nonexistent adapter settings. Entries
above require actual valid sources. Empty unused resource categories are valid.

Each located concept owns folder and its entries/options together under
locations. State has only folder. markdown, router and MCP stay at the root:
they are policy/registry concepts, not invented source directories. Adapters use
id/path entries so one selected adapter settings file has one location. There
are no parallel top-level rules/agents/skills/adapters registries, flat
*_container_folder_name fields or root/roots aliases. Reject superseded fields
with actionable diagnostics, do not implement compatibility aliases.

## Public contract naming

Use snake_case for Chameleon-owned serialized field names in every format,
including manifest/declaration YAML, JSON lockfiles and diagnostic/report
output. The discriminator is api_version, no camelCase alias. Chameleon-owned
schema definition names follow the same convention. Standard JSON Schema
keywords, externally prescribed metadata prefixes and native adapter fields
retain their owner-required spelling. User-chosen IDs, HTTP headers and
environment variable names are data, not renamed fields. Internal Go identifiers
keep idiomatic Go.

## Location and path ownership

| Value | Reference base |
| --- | --- |
| locations.rules.entries[].path | locations.rules.folder |
| locations.agents.entries[].path | locations.agents.folder |
| locations.skills.scopes.<scope>.path | locations.skills.folder |
| Local skill source.path and destination | Selected scope root |
| locations.adapters.entries[].path | locations.adapters.folder |
| Derived staging and receipts | locations.state.folder |
| Remote skill source.skill_path | Upstream repository, not harness locations |
| Markdown override keys and generated router links | Resolved harness-relative path |

Default folders are rules, agents, skills, adapters and .chameleon. Omission
uses named defaults through one shared typed resolver, init emits them. A folder
is one lower-case portable component with optional leading dot, never empty,
dot/dot-dot, separators, absolute paths or a reserved control filename.
Configured categories must be distinct and nonoverlapping. When present each is
a real harness child directory, not a symlink/file. An unused empty category may
be absent. Create a needed directory only after complete mutation preflight.

Open narrower category/scope roots, not merely the harness. Reject links that
escape to another harness directory or outside the harness. Preserve final-
symlink mutation refusal and the bounded single-writer filesystem contract.
No CLI/env/adapter override or repeated prefix is a second location source.

A folder edit changes resolution only. Never copy/move/delete sources, scan an
old folder or fall back to another config. Missing sources are diagnosed until
explicitly relocated. Changing locations.state.folder does not transfer receipts
or grant native ownership. Missing receipts preserve unknown native targets,
requiring explicit reconciliation. Managed ignore entries use the selected state
folder and preserve user text. Native OpenCode directories, upstream repository
paths and product source folders retain their own contracts.

## Rules inside their configured container

`chameleon rules add <name> [--path=<dotted-nesting>] [--format markdown]`
uses the positional leaf stem and directory-only nesting:

| Folder | Command | Source | Registered path |
| --- | --- | --- | --- |
| rules | rules add anti-slop | rules/anti-slop.md | anti-slop.md |
| rules | rules add go --path=ddd | rules/ddd/go.md | ddd/go.md |
| guidance | rules add go --path=ddd.languages | guidance/ddd/languages/go.md | ddd/languages/go.md |

Map every safe dotted --path segment literally to a directory. Do not strip a
container prefix or infer a filename suffix. Reject unsafe/empty/traversal/
absolute/separator segments and dotted/extended leaf names. Delete uses the same
leaf/nesting interpretation. Sync selects only the container or nested subtree.
A harness-root anti-slop.md remains unmanaged/untouched, not an exception or an
implicit import. Do not retain the old whole-file locator syntax.

## Markdown policy

Missing markdown/max_lines defaults to300. Init emits 300 without per-file
overrides. Explicit max_lines:null disables source/generated Markdown ceilings
only, not schema, path, metadata, ID, ownership or Go quality validation.
Positive integers choose a limit. Zero, negatives, booleans and strings are
invalid. The decoder distinguishes omission from null.

Exact-path overrides are positive integers even while disabled, but impose no
ceiling until a positive global limit is restored. Count physical lines,
including frontmatter/blanks/fences, CRLF as one terminator and no phantom line
for a final newline. Validate complete proposed AGENTS/ROUTER/rules/agents/skill
resources and final native Markdown before content writes. Unrelated Markdown
is outside the resource set. No truncation, automatic split or force bypass.
Report offending path/count/limit and explicit configuration/content remedies.

## JSON Schema and editor associations

One tracked draft 2020-12 suite is embedded from the exact published sources:

| Document kind | Schema entrypoint |
| --- | --- |
| chameleon.yaml | schemas/chameleon.schema.json |
| Standalone one-server MCP YAML | schemas/mcp-server.schema.json |
| Generated skills JSON lock | schemas/skills-lock.schema.json, no YAML modeline |

Every future Chameleon YAML kind adds an entrypoint/association in its owning
slice. Reuse shared definitions/$ref rather than a runtime/editor duplicate.
Known-field rejection, useful descriptions/types/enums/defaults/examples and
API/version discriminants belong here. Filesystem ownership/confinement, active
metadata and cross-resource identity are domain semantics. See
[MCP composition](mcp.md#mcp-schema-composition).

Generated complete YAML and maintained full templates start with the correct
unquoted comment before YAML content/document markers. Manifest uses the header
above, standalone MCP uses the same versioned prefix and mcp-server.schema.json.
Never emit a main/latest/unversioned schema hint, including development output.
Use a release tag, or an explicitly verified immutable commit for development.
Schema-source refs are strict vX.Y.Z release tags or full verified commit IDs,
not arbitrary branches/URLs. All relative references remain in that revision, no
$id rebasing to moving main. Preserve modelines/comments on normal updates and
do not rewrite user import files merely to attach an editor hint.

### Valado reference and release ownership

Valado local main d561f2be6ee74e143c841e50ebb4c9e55f78b73c pins v0.1.0 in
its init URL and example headers, uses x-release-please-version markers and
updates them through extra-files. Its apiVersion is independently namespaced.
Adopt the version separation and tagged-header behavior, not an unversioned
shortcut or copied product namespace.

Do not copy source/example rewrites into Chameleon's lightweight metadata PR
allowlist. VERSION remains the sole product-version source. Supported build/
scaffold generation derives its release schema ref from that metadata, rather
than an independently editable schema-version constant. A development build
must receive an explicit immutable schema-source ref through build metadata,
otherwise YAML-generating commands fail before writes rather than use main.
Help/version and offline validation do not require a published schema URL.
This preserves the existing policy-only release PR contract.

Prospective first-release URLs are examples, not claims that a tag exists.
Premerge editor evidence may map the same URI/reference structure to controlled
schema resources. After main/release merge, verify exact versioned raw sources
and the full reference closure before claiming published editor support. No
schema server, publisher or runtime availability fetch is introduced.

CLI validation selects known embedded schemas and resolves only their registered
resource closure with network loading disabled. User modelines/$schema values
never choose validation authority. An editor may fetch independently. Prove real
schema/dialect/reference validity, one controlled real-editor association smoke,
public CLI acceptance/refusal/no-HTTP behavior and comment preservation. Do not
mirror schema keywords through shape tests. Partial snippets/Markdown
frontmatter are not standalone YAML files, third-party tool YAML retains its own
schema.

## OKF profile and source preservation

Pin OKF 0.3 as a source-backed contract. Use YAML 1.2 core semantics, exact
frontmatter delimiters, duplicate-key diagnostics and UTF-8. Preserve unknown
metadata, comments/styles where untouched, and the complete unmodified body. No
custom tags or tool execution from metadata.

- Rule concepts are created with type Guidance, optional title/description and
  namespaced `x-chameleon-when` / `x-chameleon-unless` lists. These
  applicability fields belong to Chameleon, not the OKF standard. Unknown OKF
  type values are preserved rather than rejected as nonconformant.
- Agent concepts have type Agent and the requested literal `id` field.
  **id is a documented Chameleon extension, not OKF concept identity.** Keep it
  because the owner explicitly requested it. Other new extension fields use
  x-chameleon-* names. Agent uniqueness is by this typed role ID, while its OKF
  concept ID is derived from its resolved bundle path, agents/architect only
  under the default folder name. The literal agent id stays architect after a
  source-container rename, it is not duplicated as editable manifest identity.
- Use OKF status draft/stable/deprecated. Minimal add scaffolds may be valid
  draft concepts, registered but not routed/exported until the author supplies
  active content, description and applicability where needed. Check reports
  drafts distinctly without calling them active usable guidance. Never invent a
  model, privilege policy or full role prompt from the filename.
- SKILL.md retains its own portable skills metadata and resources. It need not
  become an OKF concept. AGENTS/ROUTER can remain plain Markdown. Reserved
  OKF-reserved control filenames are not rule concepts. No full
  attestation/executor platform is included.
- A valid OKF bundle may have missing optional metadata or broken ordinary
  links. Report optional OKF advisories separately from Chameleon errors such as
  a missing declared file, a broken required router target or a duplicate role
  ID. Do not mislabel Chameleon's stronger resource profile as OKF requirements.

For Go-native parsing/editing, evaluate maintained go.yaml.in/yaml/v4 with
node-preserving edits and tailscale/hujson for JSONC AST edits. adrg/frontmatter
may provide framing if its hook is configured for the chosen YAML parser. YAML
v4 still accepts some YAML 1.1 values when decoding into typed booleans. Inspect
node tags/lexemes and enforce the chosen YAML 1.2 core profile, rather than
silently accepting legacy yes/no/on/off coercion. No OKF SDK or Python validator
is required. Pin compatible licenses/versions/toolchain and test the actual
formats. Do not claim a dependency implements strict OKF semantics without the
owning checks. Avoid a custom parser where maintained primitives cover the need.
