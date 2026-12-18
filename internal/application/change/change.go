// Package change owns bounded source-preserving mutation plans and results.
package change

import "io/fs"

// Kind classifies one ordered mutation action.
type Kind string

const (
	// Create writes a new file where absence is expected.
	Create Kind = "create"
	// Replace atomically replaces an unchanged existing regular file.
	Replace Kind = "replace"
	// Remove deletes an unchanged owned regular file.
	Remove Kind = "remove"
	// Directory creates a missing real directory.
	Directory Kind = "directory"
)

// RootPath names the harness root directory action.
const RootPath = "."

// Snapshot is the expected or observed state of one mutation target.
type Snapshot struct {
	Exists  bool
	Regular bool
	Mode    fs.FileMode
	Data    []byte
}

// Action is one ordered plan step with proposed content and expected preimage.
type Action struct {
	Kind     Kind
	Path     string
	Data     []byte
	Expected Snapshot
	Mode     fs.FileMode
}

// Summary reports an action without file content.
type Summary struct {
	Kind Kind
	Path string
}

// Plan is a bounded ordered mutation plan with optional exclusive root creation.
type Plan struct {
	RootCreate bool
	Actions    []Action
}

// Outcome reports committed, failed and remaining actions after a commit attempt.
type Outcome struct {
	Committed []Summary
	Failed    []Summary
	Remaining []Summary
}

// Summarize returns the content-free report of one action.
func (a Action) Summarize() Summary {
	return Summary{Kind: a.Kind, Path: a.Path}
}

// Summarize converts actions to deterministic content-free summaries.
func Summarize(actions []Action) []Summary {
	summaries := make([]Summary, 0, len(actions))
	for _, action := range actions {
		summaries = append(summaries, action.Summarize())
	}
	return summaries
}

// Summarize converts plan actions to deterministic content-free summaries.
func (p Plan) Summarize() []Summary {
	return Summarize(p.Actions)
}
