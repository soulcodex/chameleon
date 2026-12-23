package skill

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Lock refreshes validated local resolutions while preserving valid remote pins.
func (s *Service) Lock(ctx context.Context, request LockRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := skillConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	resolved, lockConflicts := evidence.ResolveLock()
	if len(lockConflicts) > 0 {
		return conflictReport(request.DryRun, lockConflicts), nil
	}
	if snapshot.Lock.Present && skilldomain.LockEqual(snapshot.Lock.Lock, resolved) {
		return change.Report{DryRun: request.DryRun}, nil
	}
	lockBytes, err := s.codec.Encode(resolved)
	if err != nil {
		return change.Report{}, err
	}
	plan := change.Plan{Actions: []change.Action{lockAction(snapshot.LockSnapshot, lockBytes)}}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, plan)
}
