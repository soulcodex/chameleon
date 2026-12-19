package skill

import "errors"

const (
	codeMoveRemotePath = "skill.move_remote_path"
	codeMoveTarget     = "skill.move_target_exists"
	codeMoveCollision  = "skill.move_path_collision"
	codeMoveSource     = "skill.move_source_invalid"
	codeMoveLink       = "skill.move_link"
	movePathKindCount  = 2

	messageMoveRemotePath = "Skill move --path can relocate only a local skill source tree."
	messageMoveTarget     = "Skill move target path already exists or collides with existing data."
	messageMoveCollision  = "Skill move path overlaps another declared skill path or differs only by case."
	messageMoveSource     = "Skill move source tree is not a complete real registered payload directory."
	messageMoveLink       = "Skill move cannot relocate a link dependency outside the moved tree."

	fixMoveRemotePath = "Omit --path for a remote skill and change --destination explicitly instead."
	fixMoveTarget     = "Choose an absent target path and reconcile existing target data explicitly."
	fixMoveCollision  = "Choose disjoint target scope, source folder and destination paths without case collisions."
	fixMoveSource     = "Restore the registered source tree explicitly before retrying the move."
	fixMoveLink       = "Keep contained regular links inside the moved tree or reconcile the external dependency explicitly."
)

var (
	// ErrMoveScope reports a missing or invalid target scope identifier for move.
	ErrMoveScope = errors.New("skill move requires --scope with a declared scope id")
)
