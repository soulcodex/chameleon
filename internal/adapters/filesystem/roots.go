package filesystem

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"
	"syscall"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codePathEscape          = "path.escape"
	codeLocationSymlink     = "location.symlink"
	codeLocationDir         = "location.not_directory"
	codeResourceMissing     = "resource.missing"
	codeResourceType        = "resource.not_regular"
	messagePathEscape       = "Resource path escapes its configured location root through a link."
	messageLocationLink     = "Configured location root must be a real directory, not a symbolic link."
	messageLocationDir      = "Configured location root must be a directory."
	messageMissing          = "Declared source is missing at the resolved harness-relative location."
	messageNotRegular       = "Declared source must be a regular file or a contained link to one."
	messageReadConfined     = "read confined resource"
	messageValidateManifest = "validate manifest"
	markdownExtension       = ".md"
	fixPathEscape           = "Replace the link with a contained resource or remove the escaping path."
	fixLocationLink         = "Make the configured location a real child directory and relocate sources explicitly."
	fixMissing              = "Restore the source at the resolved path or update the manifest location or entry."
	fixNotRegular           = "Use a regular file or a link that resolves to a contained regular file."
)

type pathOutcome int

const (
	outcomeOK pathOutcome = iota
	outcomeMissing
	outcomeEscape
	outcomeNotRegular
	outcomeInvalidLink
	outcomeFatal
)

type categoryState int

const (
	categoryAbsent categoryState = iota
	categoryPresent
	categoryInvalid
)

type loader struct {
	ctx       context.Context
	root      *os.Root
	validator *schema.Validator
	snapshot  check.Snapshot
}

type safeErr struct {
	message string
	cause   error
}

func (e safeErr) Error() string { return e.message }
func (e safeErr) Unwrap() error { return e.cause }

func safeError(message string, cause error) error {
	return safeErr{message: message, cause: cause}
}

func (l *loader) addFinding(finding diagnostic.Diagnostic) {
	l.snapshot.Findings = append(l.snapshot.Findings, finding)
}

func (l *loader) addError(code, path, message, fix string) {
	l.addFinding(diagnostic.NewError(code, path, diagnostic.Position{}, message, fix))
}

func (l *loader) openCategory(folder harness.Folder) (*os.Root, categoryState, error) {
	path := string(folder)
	info, err := l.root.Lstat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, categoryAbsent, nil
		}
		return nil, categoryInvalid, safeError("inspect configured location", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		l.addError(codeLocationSymlink, path, messageLocationLink, fixLocationLink)
		return nil, categoryInvalid, nil
	}
	if !info.IsDir() {
		l.addError(codeLocationDir, path, messageLocationDir, fixLocationLink)
		return nil, categoryInvalid, nil
	}
	opened, err := l.root.OpenRoot(path)
	if err != nil {
		return nil, categoryInvalid, safeError("open configured location", err)
	}
	return opened, categoryPresent, nil
}

func (l *loader) openScope(skillsRoot *os.Root, scopePath harness.RelativePath, harnessPath string) (*os.Root, categoryState, error) {
	raw := string(scopePath)
	segments := strings.Split(raw, "/")
	current := ""
	for _, segment := range segments {
		if current == "" {
			current = segment
		} else {
			current = current + "/" + segment
		}
		info, err := skillsRoot.Lstat(current)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
				return nil, categoryAbsent, nil
			}
			return nil, categoryInvalid, safeError("inspect skill scope root", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			l.addError(codeLocationSymlink, harnessPath, messageLocationLink, fixLocationLink)
			return nil, categoryInvalid, nil
		}
		if !info.IsDir() {
			l.addError(codeLocationDir, harnessPath, messageLocationDir, fixLocationLink)
			return nil, categoryInvalid, nil
		}
	}
	opened, err := skillsRoot.OpenRoot(raw)
	if err != nil {
		return nil, categoryInvalid, safeError("open skill scope root", err)
	}
	return opened, categoryPresent, nil
}

func classifyPathError(err error, action string) (pathOutcome, error) {
	if isPathEscape(err) {
		return outcomeEscape, nil
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return outcomeMissing, nil
	}
	if errors.Is(err, syscall.ELOOP) {
		return outcomeInvalidLink, nil
	}
	return outcomeFatal, safeError(action, err)
}

func statContained(root *os.Root, rel string) (fs.FileInfo, pathOutcome, error) {
	info, err := root.Stat(rel)
	if err != nil {
		outcome, safe := classifyPathError(err, "inspect confined resource")
		return nil, outcome, safe
	}
	return info, outcomeOK, nil
}

func readContained(root *os.Root, rel string) ([]byte, pathOutcome, error) {
	info, outcome, err := statContained(root, rel)
	if outcome != outcomeOK {
		return nil, outcome, err
	}
	if !info.Mode().IsRegular() {
		return nil, outcomeNotRegular, nil
	}
	file, err := root.Open(rel)
	if err != nil {
		outcome, safe := classifyPathError(err, "open confined resource")
		return nil, outcome, safe
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil {
		return nil, outcomeFatal, safeError("inspect confined resource", err)
	}
	if !opened.Mode().IsRegular() {
		return nil, outcomeNotRegular, nil
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, outcomeFatal, safeError(messageReadConfined, err)
	}
	return data, outcomeOK, nil
}

func isPathEscape(err error) bool {
	return err != nil && strings.Contains(err.Error(), "path escapes from parent")
}

func (l *loader) recordOutcome(outcome pathOutcome, path string, cause error) error {
	switch outcome {
	case outcomeMissing:
		l.addError(codeResourceMissing, path, messageMissing, fixMissing)
	case outcomeEscape, outcomeInvalidLink:
		l.addError(codePathEscape, path, messagePathEscape, fixPathEscape)
	case outcomeNotRegular:
		l.addError(codeResourceType, path, messageNotRegular, fixNotRegular)
	case outcomeFatal:
		if cause != nil {
			return cause
		}
		return safeError(messageReadConfined, nil)
	case outcomeOK:
	}
	return nil
}
