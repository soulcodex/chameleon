// Package change owns bounded source-preserving mutation plans and results.
package change

import "io/fs"

// Scope identifies which apply root owns one action.
type Scope string

const (
	// ScopeSource is the selected portable harness root and its state.
	ScopeSource Scope = "source"
	// ScopeTarget is the selected OpenCode configuration root.
	ScopeTarget Scope = "target"
)

// Kind classifies one ordered mutation action.
type Kind string

const (
	// Create writes a new file where absence is expected.
	Create Kind = "create"
	// Replace atomically replaces an unchanged existing regular file.
	Replace Kind = "replace"
	// Symlink creates or atomically replaces an entry with a symbolic link.
	Symlink Kind = "symlink"
	// Remove deletes an unchanged owned regular file.
	Remove Kind = "remove"
	// Directory creates a missing real directory.
	Directory Kind = "directory"
	// Rename moves one real directory tree to an absent destination path.
	Rename Kind = "rename"
)

// RootPath names the harness root directory action.
const RootPath = "."

// Snapshot is the expected or observed state of one mutation target.
type Snapshot struct {
	Exists     bool
	Regular    bool
	Symlink    bool
	LinkTarget string
	Mode       fs.FileMode
	Data       []byte
}

// TreeEntryKind classifies one captured tree entry.
type TreeEntryKind string

const (
	// TreeDirectory is a real directory entry.
	TreeDirectory TreeEntryKind = "directory"
	// TreeRegular is a regular file entry.
	TreeRegular TreeEntryKind = "regular"
	// TreeSymlink is a symbolic link entry with its raw target.
	TreeSymlink TreeEntryKind = "symlink"
	// TreeOther is any other special file entry.
	TreeOther TreeEntryKind = "other"
)

// TreeEntry is one exact confined tree preimage record.
type TreeEntry struct {
	Path       string
	Kind       TreeEntryKind
	Mode       fs.FileMode
	Data       []byte
	LinkTarget string
}

// TreeSnapshot is the expected preimage of one root-confined directory tree.
type TreeSnapshot struct {
	Exists    bool
	Directory bool
	Mode      fs.FileMode
	Entries   []TreeEntry
}

// Action is one ordered plan step with proposed content and expected preimage.
type Action struct {
	Kind         Kind
	Scope        Scope
	Path         string
	Target       string
	Data         []byte
	Expected     Snapshot
	ExpectedTree TreeSnapshot
	Mode         fs.FileMode
}

// Summary reports an action without file content.
type Summary struct {
	Kind   Kind
	Scope  Scope
	Path   string
	Target string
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
	return Summary{Kind: a.Kind, Scope: a.Scope, Path: a.Path, Target: a.Target}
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
