package skill

import (
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

func payloadCreateActions(target harness.ResourcePath, files []skilldomain.PayloadFile) []change.Action {
	actions := make([]change.Action, 0, len(files))
	for _, file := range files {
		action := change.CreateAction(string(target)+"/"+file.Path, file.Content)
		action.Mode = change.DesiredFileMode(file.Executable)
		actions = append(actions, action)
	}
	return actions
}
