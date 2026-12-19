package filesystem

import (
	"context"
	"os"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/change"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	codeStoreLockNotRegular = "lock.not_regular"
	messageStoreLockRegular = "Skills lock must be a regular file for skill operations."
	fixStoreLockRegular     = "Replace the lock path with a regular file or remove it explicitly."
)

// LoadSkillManifest reads the selected harness manifest without scanning skill payloads.
func (m *Mutator) LoadSkillManifest(ctx context.Context, request skillapp.ManifestLoadRequest) (skillapp.IntentSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.IntentSnapshot{}, err
	}
	rootPath, root, err := openSelectedHarnessRoot(request.Selection, m.cwd)
	if err != nil {
		return skillapp.IntentSnapshot{}, err
	}
	defer func() { _ = root.Close() }()
	manifestSnapshot, manifest, valid, findings, err := loadSkillManifestRoot(ctx, root, m.validator)
	if err != nil {
		return skillapp.IntentSnapshot{}, err
	}
	return skillapp.IntentSnapshot{
		Root:             rootPath,
		Manifest:         manifest,
		ManifestValid:    valid,
		ManifestSnapshot: manifestSnapshot,
		Findings:         findings,
	}, nil
}

// LoadSkills reads the selected manifest, lock and confined payload scans without writing.
func (m *Mutator) LoadSkills(ctx context.Context, request skillapp.LoadRequest) (skillapp.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.Snapshot{}, err
	}
	rootPath, root, err := openSelectedHarnessRoot(request.Selection, m.cwd)
	if err != nil {
		return skillapp.Snapshot{}, err
	}
	defer func() { _ = root.Close() }()
	manifestSnapshot, manifest, valid, manifestFindings, err := loadSkillManifestRoot(ctx, root, m.validator)
	if err != nil {
		return skillapp.Snapshot{}, err
	}
	snapshot := skillapp.Snapshot{
		Root:             rootPath,
		Manifest:         manifest,
		ManifestValid:    valid,
		ManifestSnapshot: manifestSnapshot,
		ManifestFindings: manifestFindings,
		LockFindings:     make([]diagnostic.Diagnostic, 0),
		Scans:            make([]skilldomain.EntryScan, 0),
		ScanFindings:     make([]diagnostic.Diagnostic, 0),
	}
	lockSnapshot, err := readMutationSnapshot(root, lockFileName)
	if err != nil {
		return skillapp.Snapshot{}, err
	}
	snapshot.LockSnapshot = lockSnapshot
	if lockSnapshot.Exists {
		if !lockSnapshot.Regular {
			snapshot.Lock = skilldomain.LockState{Present: true}
			snapshot.LockFindings = append(snapshot.LockFindings, diagnostic.NewError(
				codeStoreLockNotRegular, lockFileName, diagnostic.Position{}, messageStoreLockRegular, fixStoreLockRegular,
			))
		} else {
			lockModel, lockValid, lockFindings, decodeErr := manifestadapter.DecodeLock(m.validator, lockSnapshot.Data, lockFileName)
			if decodeErr != nil {
				return skillapp.Snapshot{}, safeError("validate skills lock", decodeErr)
			}
			snapshot.Lock = skilldomain.LockState{Present: true, Valid: lockValid, Lock: lockModel}
			snapshot.LockFindings = append(snapshot.LockFindings, lockFindings...)
		}
	}
	if !valid {
		return snapshot, nil
	}
	scanResult, err := scanManifestSkillEntries(ctx, root, manifest)
	if err != nil {
		return skillapp.Snapshot{}, err
	}
	snapshot.Scans = scanResult.Scans
	snapshot.ScanFindings = scanResult.Findings
	return snapshot, nil
}

// ScanEntry reads and validates one selected local declaration tree without writing.
func (m *Mutator) ScanEntry(ctx context.Context, request skillapp.EntryScanRequest) (skillapp.EntryScanResult, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.EntryScanResult{}, err
	}
	_, root, err := openSelectedHarnessRoot(request.Selection, m.cwd)
	if err != nil {
		return skillapp.EntryScanResult{}, err
	}
	defer func() { _ = root.Close() }()
	result := skillapp.EntryScanResult{Findings: make([]diagnostic.Diagnostic, 0)}
	skills := request.Manifest.Locations.Skills
	basePath, ok := skills.LocalSourcePath(request.Entry)
	if !ok {
		return skillapp.EntryScanResult{}, safeError("resolve skill source path", nil)
	}
	baseHarness := string(basePath)
	scan := skilldomain.EntryScan{Entry: request.Entry, HarnessBase: baseHarness}
	categoryRoot, state, findings, err := openCategory(root, skills.Folder)
	if err != nil {
		return result, err
	}
	result.Findings = append(result.Findings, findings...)
	if categoryRoot != nil {
		defer func() { _ = categoryRoot.Close() }()
	}
	if state == categoryInvalid {
		result.Scan = scan
		return result, nil
	}
	if state == categoryAbsent {
		scan.Missing = true
		appendOutcomeFinding(&scan.Findings, outcomeMissing, baseHarness)
		result.Scan = scan
		return result, nil
	}
	harnessScope, ok := skills.ScopeRootPath(request.Entry.Scope)
	if !ok {
		result.Scan = scan
		return result, nil
	}
	scopeRoot, scopeState, scopeFindings, err := openScopeRoot(
		categoryRoot, skills.Scopes[request.Entry.Scope], string(harnessScope),
	)
	if err != nil {
		return result, err
	}
	result.Findings = append(result.Findings, scopeFindings...)
	if scopeRoot != nil {
		defer func() { _ = scopeRoot.Close() }()
	}
	if scopeState == categoryInvalid {
		result.Scan = scan
		return result, nil
	}
	if scopeState == categoryAbsent {
		scan.Missing = true
		appendOutcomeFinding(&scan.Findings, outcomeMissing, baseHarness)
		result.Scan = scan
		return result, nil
	}
	tree, err := scanSkillTree(ctx, scopeRoot, request.Entry.Source.Path, baseHarness, request.Manifest.Markdown)
	if err != nil {
		return result, err
	}
	scan.PayloadSHA256 = tree.Digest
	scan.DigestAvailable = tree.DigestAvailable
	scan.Missing = tree.Missing
	scan.Resources = tree.Resources
	scan.Files = tree.Files
	scan.Findings = tree.Findings
	result.Scan = scan
	return result, nil
}

func loadSkillManifestRoot(ctx context.Context, root *os.Root, validator *schema.Validator) (change.Snapshot, harness.Manifest, bool, []diagnostic.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return change.Snapshot{}, harness.Manifest{}, false, nil, err
	}
	manifestSnapshot, err := readMutationSnapshot(root, manifestName)
	if err != nil {
		return change.Snapshot{}, harness.Manifest{}, false, nil, err
	}
	if !manifestSnapshot.Exists {
		return change.Snapshot{}, harness.Manifest{}, false, nil, errRootManifest
	}
	data := manifestSnapshot.Data
	if !manifestSnapshot.Regular {
		var outcome pathOutcome
		data, outcome, err = readContained(root, manifestName)
		if err != nil {
			return change.Snapshot{}, harness.Manifest{}, false, nil, err
		}
		if outcome != outcomeOK {
			findings := make([]diagnostic.Diagnostic, 0)
			appendOutcomeFinding(&findings, outcome, manifestName)
			return manifestSnapshot, harness.Manifest{}, false, findings, nil
		}
	}
	domainManifest, findings, err := manifestadapter.ParseManifest(data, manifestName, validator)
	if err != nil {
		return change.Snapshot{}, harness.Manifest{}, false, nil, safeError(messageValidateManifest, err)
	}
	return manifestSnapshot, domainManifest, !diagnostic.HasErrors(findings), findings, nil
}
