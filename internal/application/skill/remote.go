package skill

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type selectedPayloadFile struct {
	RepoPath string
	Path     string
	Kind     EntryKind
	Size     int64
	BlobID   string
}

type selectedPayload struct {
	Dir   harness.RepositoryPath
	Base  string
	Files []selectedPayloadFile
}

type validatedPayload struct {
	Selection selectedPayload
	Digest    string
	Files     []skilldomain.PayloadFile
	Findings  []diagnostic.Diagnostic
}

func validateResolvedSnapshot(snapshot ResolvedSnapshot) error {
	if !skilldomain.CommitID(snapshot.Commit) || !skilldomain.CommitID(snapshot.TreeID) ||
		!skilldomain.ValidRefSelector(snapshot.ResolvedRef) {
		return ErrAcquisitionMalformed
	}
	return nil
}

func discoveredSkillDirectories(entries []SnapshotEntry) []string {
	found := make(map[string]bool)
	for _, entry := range entries {
		if entry.Kind != EntryRegular && entry.Kind != EntryExecutable {
			continue
		}
		if pathBase(entry.Path) != skillMDName {
			continue
		}
		directory := pathDir(entry.Path)
		if directory == "" {
			directory = "."
		}
		if _, err := harness.ParseRepositoryPath(directory); err != nil {
			continue
		}
		found[directory] = true
	}
	directories := make([]string, 0, len(found))
	for directory := range found {
		directories = append(directories, directory)
	}
	sort.Strings(directories)
	return directories
}

func selectPayloadDirectories(candidates, requested []string, all bool) ([]string, []diagnostic.Diagnostic) {
	if all {
		if len(candidates) == 0 {
			return nil, []diagnostic.Diagnostic{selectionConflict(codeInstallSelectionEmpty, messageSelectionEmpty, fixSelection)}
		}
		return append([]string(nil), candidates...), nil
	}
	if len(requested) > 0 {
		candidateSet := make(map[string]bool, len(candidates))
		for _, candidate := range candidates {
			candidateSet[candidate] = true
		}
		conflicts := make([]diagnostic.Diagnostic, 0)
		selected := make([]string, 0, len(requested))
		for _, path := range requested {
			if !candidateSet[path] {
				conflicts = append(conflicts, selectionConflict(
					codeInstallSelectionUnknown, fmt.Sprintf(messageSelectionUnknown, path), fixSelection,
				))
				continue
			}
			selected = append(selected, path)
		}
		sort.Strings(selected)
		return selected, conflicts
	}
	if len(candidates) == 0 {
		return nil, []diagnostic.Diagnostic{selectionConflict(codeInstallSelectionEmpty, messageSelectionEmpty, fixSelection)}
	}
	if len(candidates) == 1 {
		return candidates, nil
	}
	message := fmt.Sprintf(messageSelectionAmbiguous, strings.Join(candidates, ", "))
	return nil, []diagnostic.Diagnostic{selectionConflict(codeInstallSelectionAmb, message, fixSelection)}
}

func selectionConflict(code, message, fix string) diagnostic.Diagnostic {
	return conflict(code, manifestName, message, fix)
}

func buildSelectedPayloads(entries []SnapshotEntry, directories []harness.RepositoryPath) ([]selectedPayload, []diagnostic.Diagnostic) {
	payloads := make([]selectedPayload, 0, len(directories))
	conflicts := make([]diagnostic.Diagnostic, 0)
	var totalBytes int64
	totalFiles := 0
	for _, directory := range directories {
		prefix := ""
		if directory != "." {
			prefix = string(directory) + "/"
		}
		files := make([]selectedPayloadFile, 0)
		hasSkill := false
		for _, entry := range entries {
			if prefix != "" && !strings.HasPrefix(entry.Path, prefix) {
				continue
			}
			relative := strings.TrimPrefix(entry.Path, prefix)
			if !skilldomain.ValidResourcePath(relative) {
				conflicts = append(conflicts, selectionConflict(
					codeInstallPayloadPath, messagePayloadPath, fixPayloadPath,
				))
				continue
			}
			if entry.Kind != EntryRegular && entry.Kind != EntryExecutable {
				conflicts = append(conflicts, selectionConflict(
					codeInstallPayloadKind, messagePayloadKind, fixPayloadKind,
				))
				continue
			}
			if entry.Size < 0 {
				conflicts = append(conflicts, selectionConflict(
					codeInstallPayloadLimit, fmt.Sprintf(messagePayloadLimit, maxSelectedPayloadBytes, maxSelectedPayloadFiles),
					fixPayloadLimit,
				))
				continue
			}
			if relative == skillMDName {
				hasSkill = true
			}
			totalBytes += entry.Size
			totalFiles++
			files = append(files, selectedPayloadFile{
				RepoPath: entry.Path,
				Path:     relative,
				Kind:     entry.Kind,
				Size:     entry.Size,
				BlobID:   entry.BlobID,
			})
		}
		if !hasSkill {
			conflicts = append(conflicts, selectionConflict(
				codeInstallPayloadPath, messagePayloadPath, fixPayloadPath,
			))
		}
		sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
		payloads = append(payloads, selectedPayload{Dir: directory, Files: files})
	}
	if totalBytes > maxSelectedPayloadBytes || totalFiles > maxSelectedPayloadFiles {
		conflicts = append(conflicts, selectionConflict(
			codeInstallPayloadLimit, fmt.Sprintf(messagePayloadLimit, maxSelectedPayloadBytes, maxSelectedPayloadFiles),
			fixPayloadLimit,
		))
	}
	return payloads, conflicts
}

func fetchAndInspectPayloads(ctx context.Context, acquisition Acquisition, scratch Scratch, repository skilldomain.Repository, snapshot ResolvedSnapshot, payloads []selectedPayload, policy harness.MarkdownPolicy) ([]validatedPayload, []diagnostic.Diagnostic, error) {
	validated := make([]validatedPayload, 0, len(payloads))
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, payload := range payloads {
		inspectFiles := make([]PayloadInspectFile, 0, len(payload.Files))
		for _, file := range payload.Files {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
			name, writer, err := scratch.CreateWriter(file.Size)
			if err != nil {
				return nil, nil, err
			}
			fetchErr := acquisition.FetchBlob(ctx, BlobRequest{
				Repository: repository,
				Commit:     snapshot.Commit,
				TreeID:     snapshot.TreeID,
				Path:       file.RepoPath,
				BlobID:     file.BlobID,
				Size:       file.Size,
			}, writer)
			closeErr := writer.Close()
			if fetchErr != nil {
				return nil, nil, fetchErr
			}
			if closeErr != nil {
				return nil, nil, ErrAcquisitionScratch
			}
			inspectFiles = append(inspectFiles, PayloadInspectFile{
				Path:        file.Path,
				ScratchName: name,
				Size:        file.Size,
				Executable:  file.Kind == EntryExecutable,
			})
		}
		inspection, err := scratch.Inspect(ctx, PayloadInspectRequest{
			HarnessBase: payload.Base,
			Policy:      policy,
			Files:       inspectFiles,
		})
		if err != nil {
			return nil, nil, err
		}
		conflicts = append(conflicts, diagnostic.Errors(inspection.Findings)...)
		if !inspection.DigestAvailable || inspection.Digest == "" {
			if !hasConflictCode(conflicts, codeInstallPayloadDigest) {
				conflicts = append(conflicts, selectionConflict(
					codeInstallPayloadDigest, messagePayloadDigest, fixPayloadDigest,
				))
			}
		}
		validated = append(validated, validatedPayload{
			Selection: payload,
			Digest:    inspection.Digest,
			Files:     inspection.Files,
			Findings:  inspection.Findings,
		})
	}
	return validated, conflicts, nil
}

func hasConflictCode(conflicts []diagnostic.Diagnostic, code string) bool {
	for _, finding := range conflicts {
		if finding.Code == code {
			return true
		}
	}
	return false
}

func pathBase(repositoryPath string) string {
	index := strings.LastIndex(repositoryPath, "/")
	if index < 0 {
		return repositoryPath
	}
	return repositoryPath[index+1:]
}

func pathDir(repositoryPath string) string {
	index := strings.LastIndex(repositoryPath, "/")
	if index < 0 {
		return ""
	}
	return repositoryPath[:index]
}
