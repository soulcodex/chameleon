# Skills

## M1 skills management and one lock

Full skill-management workflows are required before the first release. The
owner selected the lifecycle boundary, not the entire upstream product:
watch/service, self-update, telemetry, AI overlap and scanner integrations are
excluded. Private sources use HTTPS with explicit environment-token references,
not SSH, system Git helpers, gh or Node fallbacks. This supersedes the former
local-only M1/post-release organizer plan.

### Evidence-backed parity boundary

The reference is skill-organizer v1.5.1 at
74fce36ca3225f7a38212c79d282041bd8abfb6a. Its CLI is already Go but delegates
acquisition to skills/npx. Its user-facing model has no native scopes or
harness-wide resolution lock. The repository's own skills-lock.json belongs to
its installed development skill, not an organizer-managed user lock. Shared,
work and personal composition come from the supplied harness wrapper.

The npm wrapper is marked UNLICENSED and no reuse license was found in the
pinned repository root. Independently implement public behavior, never copy its
code/docs/assets or assume a dependency license grants a license to this app.
The contract below preserves useful capabilities but deliberately replaces
upstream unsafe/implicit side effects with the accepted Chameleon boundaries.

| Lifecycle capability | Chameleon M1 contract |
| --- | --- |
| Add and select skills | Install from HTTPS Git or local import, choose one/multiple/all discovered skill paths and destination scope/folder, preserve complete resources |
| Inspect/status | Offline list/inspect source, scope, enabled state, locked revision, provenance and local drift |
| Organize/flatten | Explicit scope folders and stable skill IDs produce a flat selected profile, with collisions diagnosed before writes |
| Enable/disable | Edit declared state, keep installed payload and lock, omit disabled skills from staged/native output |
| Move unmanaged/local skills | Explicit import of one selected existing tree, original retained. Managed scope/folder move is explicit. No silent native takeover |
| Remove | Remove membership/lock and unchanged owned downloaded payload, retain original local/imported source and unrelated output |
| Check/apply updates | Explicit network inspection and update, latest within declared selector, exact revision/digest recorded. No automatic notifications or background .updates cache |
| Recover provenance | Explicit candidate source/ref plus exact payload match, never a guessed fetch from untrusted frontmatter |
| Scopes and profiles | Generic user-defined scopes and composed profiles, shared/work/personal examples, one selected native profile at a time |
| Unique lock | One generated root chameleon.skills.lock.json for every scope, deterministic, reproducible and never an alternate authoring manifest |

CLI grammar need not be byte-compatible with skill-organizer. Functional parity
is against this selected lifecycle inventory. Native field normalization stays
in adapters, not destructive source-frontmatter rewrites. There is no clone
command requirement, mandatory daemon or global app registry.

### Manifest intent and scoped identity

locations.skills owns folder/scopes/profiles/entries together, not a second
top-level skills registry. Init creates shared relative to the skills container
(default skills/shared), a default profile containing shared and an empty
generated lock. Scope/profile names are generic portable IDs. Adding
work/personal is optional, not a fixed whitelist. A typical configured example:

```yaml
locations:
  skills:
    folder: skills
    default_profile: personal
    scopes:
      shared: {path: shared}
      work: {path: work}
      personal: {path: personal}
    profiles:
      work: {scopes: [shared, work]}
      personal: {scopes: [shared, personal]}
    entries:
      - id: local-review
        scope: shared
        enabled: true
        source: {type: local, path: local-review}
      - id: remote-review
        scope: work
        enabled: true
        source:
          type: git
          repository: https://example.invalid/team/skills.git
          skill_path: skills/remote-review
          ref: refs/heads/main
          token_env: OPTIONAL_SKILLS_TOKEN
```

A scope/id pair identifies one declaration and lock entry. The local source path
and optional destination folder are confined relative paths under the selected
scope, not shell inputs or copied container prefixes. Remote source selection
remains relative to the upstream repository. Destination defaults to the scope
root plus ID. An omitted ID may use a valid discovered path basename, never
lossy normalization. --id handles an explicit single-skill alias. Conflicting
composed output IDs are errors rather than silent precedence overrides,
including conflicts between shared and work. Disjoint profiles can intentionally
use different scoped versions of one ID. Referenced scopes cannot be deleted.
Local imports preserve original trees. An explicitly selected external import
directory is opened as its own read-only root, with no neighboring/home scan.
Only its canonical copied destination and registered source paths belong to the
bundle. Imported remote metadata is data, not proof of source identity or
permission to fetch. Legacy .old backups/native symlinks are not automatically
adopted or removed.

### Generated lock and reproducibility

Use one versioned JSON lock at chameleon.skills.lock.json. It contains sorted
scope/id entries with declaration digest, sanitized source repository/skill path
and requested selector, immutable resolved Git commit for remote sources,
canonical destination and content SHA-256. Define stable hashing over sorted
relative file paths, file bytes and executable-mode bits. No timestamps, token
values, machine-specific paths, per-scope lockfiles or user-editable source
intent go in it. Local entries have validated local-content digests instead of
invented Git revisions. The lock is generated and suitable for version control.

Install/update/remove/move refresh their selected manifest/payload/lock plan
together under fail-fast semantics. This is not a multi-file transaction or
automatic rollback. Missing/invalid/stale lock, declaration mismatch, unowned
payload and installed-content drift are offline check findings. Existing lock
schema unknowns are diagnosed, never silently rewritten. skill lock can refresh
validated local declarations and preserve remote pins, but cannot bless edited
remote bytes or invent lost upstream revision evidence. A missing remote lock
requires explicit source acquisition/verification, not relock-by-guessing.

Ordinary skill sync and global sync are offline and lock-preserving. They use
already verified installed payload, never implicitly acquire or advance latest.
Missing payload requests explicit install --locked. --locked acquisition uses
only the recorded immutable revision/content hash, failing rather than falling
back to a changed branch. check-updates inspects declared branch/selector tips,
without protected-content changes. update explicitly resolves the newest
matching revision and records it. Commit and exact-tag selectors stay pinned
unless changed explicitly. Local edits to a remote installation block update,
with no force overwrite, implicit merge or loss of local safety patches.

### Acquisition, credentials and native isolation

Go-native HTTPS acquisition supports owner/repo shorthand and HTTPS Git sources.
Use standard HTTP/archive primitives where sufficient, maintained in-process Git
for required clone/ref behavior. go-git is a researched candidate, with
version/license/transport checks owned by Slice 09. No skills/npx/Node/git/gh
subprocess, Git hook, submodule or downloaded script execution is included.
Public sources need no credentials. Offline check validates token_env syntax
without requiring network credentials for an already locked installation.
Private HTTPS acquisition reads only explicit token_env values, never URL
userinfo, .env, helper fallback or stored OAuth state. Reject credential-bearing
URL forms and do not forward secrets across origins.

Acquisition writes only bounded private operation scratch until the entire
payload and proposed canonical/manifest/lock mutation validate. Transfer/unpack
limits, HTTPS verification, path/link/special-file/case checks and cancellation
belong to the acquisition adapter. Preserve file bytes, source metadata,
resources and modes. No post-install optional scanner substitutes for preflight
validation. Validation failure changes no canonical config/lock/installed/native
content, while commit-time I/O failure reports partial actions and stops.
Scratch cleanup touches only this operation's recorded scratch. Dry-run remote
inspection may need scratch/network, reports that honestly and never activates
or changes protected content. Offline check/doctor remain strictly no-write,
no-network and no-subprocess.

Native export selects the requested skills profile, then copies only its enabled
locked skills into the owned OpenCode view. Staging and live output stay
separate, so install/update/sync cannot indirectly activate changed skill
instructions. Only explicit native --apply changes what OpenCode loads. Keep
adapter-specific metadata transforms out of upstream source and the canonical
digest. Skills are untrusted instructions/resources, and a verified hash is
integrity, not a safety certification or permission to execute a script.
