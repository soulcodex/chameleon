package skill

import (
	"bytes"
	"context"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// RecoverMetadata verifies one declared remote installation against an explicit candidate.
func (s *Service) RecoverMetadata(ctx context.Context, request RecoverRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	if request.Key == "" || request.Source == "" {
		return change.Report{}, ErrRecoverRequest
	}
	scope, id, err := parseSkillKey(request.Key)
	if err != nil {
		return change.Report{}, err
	}
	if request.Ref != "" && !skilldomain.ValidRefSelector(request.Ref) {
		return change.Report{}, skilldomain.ErrInvalidRefSelector
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := skillConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	entry, ok := findManifestEntry(snapshot.Manifest, scope, id)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRecoverSelection, manifestName, messageRecoverSelection, fixRecoverSelection),
		}), nil
	}
	if entry.Source.Kind != harness.SkillSourceGit {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRecoverTarget, manifestName, messageRecoverTarget, fixRecoverTarget),
		}), nil
	}
	declaredRepository, err := skilldomain.ParseRepository(entry.Source.Repository)
	if err != nil {
		return change.Report{}, err
	}
	candidateRepository, err := skilldomain.ParseRepository(request.Source)
	if err != nil {
		return change.Report{}, err
	}
	if candidateRepository.Canonical != declaredRepository.Canonical {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRecoverSource, manifestName, messageRecoverSource, fixRecoverSource),
		}), nil
	}
	target, ok := snapshot.Manifest.Locations.Skills.DestinationPath(entry)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRecoverTarget, manifestName, messageRecoverTarget, fixRecoverTarget),
		}), nil
	}
	inspection, err := s.installStore.InspectInstall(ctx, InstallInspectRequest{
		Selection: request.Selection,
		Manifest:  snapshot.Manifest,
		Targets:   []harness.ResourcePath{target},
	})
	if err != nil {
		return change.Report{}, err
	}
	targetState := inspection.Targets[0]
	if len(targetState.Findings) > 0 {
		return conflictReport(request.DryRun, targetState.Findings), nil
	}
	if !targetState.Tree.Exists || !targetState.Tree.Directory {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{mismatchConflict(target, "")}), nil
	}
	acquisition := s.acquisition.NewSession()
	requestedRef := request.Ref
	if requestedRef == "" {
		requestedRef = entry.Source.Ref
	}
	resolved, err := acquisition.Resolve(ctx, ResolveRequest{
		Repository:   declaredRepository,
		RequestedRef: requestedRef,
		TokenEnv:     entry.Source.TokenEnv,
	})
	if err != nil {
		return change.Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	if err := validateResolvedSnapshot(resolved); err != nil {
		return change.Report{}, err
	}
	selectorConflict, selectorErr := verifyRecoverySelector(
		ctx, acquisition, declaredRepository, entry, request.Ref, resolved,
	)
	if selectorErr != nil {
		return change.Report{}, selectorErr
	}
	if selectorConflict != nil {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{*selectorConflict}), nil
	}
	scratch, err := s.installStore.CreateScratch(ctx, snapshot.Root)
	if err != nil {
		return change.Report{}, err
	}
	defer func() { _ = scratch.Cleanup() }()
	budget := &selectedPayloadBudget{}
	payloads, payloadConflicts := buildSelectedPayloads(
		resolved.Entries, []harness.RepositoryPath{entry.Source.SkillPath}, budget,
	)
	if len(payloadConflicts) > 0 {
		return conflictReport(request.DryRun, payloadConflicts), nil
	}
	payloads[0].Base = string(target)
	validated, validationConflicts, err := fetchAndInspectPayloads(
		ctx, acquisition, scratch, declaredRepository, resolved, payloads, snapshot.Manifest.Markdown,
	)
	if err != nil {
		return change.Report{}, err
	}
	if len(validationConflicts) > 0 {
		return conflictReport(request.DryRun, validationConflicts), nil
	}
	if len(validated) == 0 || validated[0].Digest == "" {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRecoverPayload, manifestName, messageRecoverPayload, fixRecoverPayload),
		}), nil
	}
	if conflicts := compareRecoveryTarget(target, targetState, validated[0].Files); len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	lockEntry, hasLockEntry := findLockEntry(snapshot.Lock.Lock, scope, id)
	if snapshot.Lock.Present && hasLockEntry {
		if !skilldomain.DeclarationMatches(entry, lockEntry) ||
			lockEntry.Source.Type != harness.SkillSourceGit ||
			!skilldomain.CommitID(lockEntry.Source.ResolvedCommit) ||
			lockEntry.ContentSHA256 != validated[0].Digest {
			return conflictReport(request.DryRun, []diagnostic.Diagnostic{
				conflict(codeRecoverLock, lockName, messageRecoverLock, fixRecoverLock),
			}), nil
		}
		return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: []change.Action{}})
	}
	baseLock := skilldomain.Lock{SchemaVersion: skilldomain.LockSchemaVersion, Entries: []skilldomain.LockEntry{}}
	if snapshot.Lock.Present {
		baseLock = snapshot.Lock.Lock
	}
	resolvedLock, lockConflicts := skilldomain.ExtendRemoteLock(baseLock, entry, resolved.Commit, validated[0].Digest)
	if len(lockConflicts) > 0 {
		return conflictReport(request.DryRun, lockConflicts), nil
	}
	lockBytes, err := s.codec.Encode(resolvedLock)
	if err != nil {
		return change.Report{}, err
	}
	plan := change.Plan{Actions: []change.Action{lockAction(snapshot.LockSnapshot, lockBytes)}}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, plan)
}

func verifyRecoverySelector(
	ctx context.Context,
	acquisition Acquisition,
	repository skilldomain.Repository,
	entry harness.SkillEntry,
	candidateRef string,
	resolved ResolvedSnapshot,
) (*diagnostic.Diagnostic, error) {
	if skilldomain.ExactCommitRef(entry.Source.Ref) && resolved.Commit != entry.Source.Ref {
		finding := conflict(codeRecoverSelector, manifestName, messageRecoverSelector, fixRecoverSelector)
		return &finding, nil
	}
	if !strings.HasPrefix(entry.Source.Ref, "refs/tags/") || candidateRef == "" || candidateRef == entry.Source.Ref {
		return nil, nil
	}
	declared, err := acquisition.Resolve(ctx, ResolveRequest{
		Repository:   repository,
		RequestedRef: entry.Source.Ref,
		TokenEnv:     entry.Source.TokenEnv,
	})
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validateResolvedSnapshot(declared); err != nil {
		return nil, err
	}
	if declared.Commit != resolved.Commit {
		finding := conflict(codeRecoverSelector, manifestName, messageRecoverSelector, fixRecoverSelector)
		return &finding, nil
	}
	return nil, nil
}

func compareRecoveryTarget(target harness.ResourcePath, targetState TargetInspection, expected []skilldomain.PayloadFile) []diagnostic.Diagnostic {
	expectedByPath := make(map[string]skilldomain.PayloadFile, len(expected))
	for _, file := range expected {
		expectedByPath[file.Path] = file
	}
	seen := make(map[string]bool, len(expected))
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, existing := range targetState.Tree.Entries {
		if existing.Kind == change.TreeDirectory {
			continue
		}
		if existing.Kind != change.TreeRegular {
			conflicts = append(conflicts, mismatchConflict(target, existing.Path))
			continue
		}
		file, ok := expectedByPath[existing.Path]
		if !ok || treeEntryExecutable(existing) != file.Executable || !bytes.Equal(existing.Data, file.Content) {
			conflicts = append(conflicts, mismatchConflict(target, existing.Path))
			continue
		}
		seen[existing.Path] = true
	}
	for _, file := range expected {
		if !seen[file.Path] {
			conflicts = append(conflicts, mismatchConflict(target, file.Path))
		}
	}
	return conflicts
}

func mismatchConflict(target harness.ResourcePath, relative string) diagnostic.Diagnostic {
	path := string(target)
	if relative != "" {
		path = path + "/" + relative
	}
	return conflict(codeRecoverMismatch, path, messageRecoverMismatch, fixRecoverMismatch)
}
