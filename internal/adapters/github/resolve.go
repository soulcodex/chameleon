package github

import (
	"context"
	"errors"
	"sort"
	"strings"

	gogithub "github.com/google/go-github/v93/github"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	refsPrefix                = "refs/"
	refHeadsPrefix            = "refs/heads/"
	refTagsPrefix             = "refs/tags/"
	refHeadsLookupPrefix      = "heads/"
	refTagsLookupPrefix       = "tags/"
	regularBlobMode           = "100644"
	executableBlobMode        = "100755"
	symlinkBlobMode           = "120000"
	gitlinkMode               = "160000"
	gitlinkType               = "commit"
	directoryTreeMode         = "040000"
	directoryTreeType         = "tree"
	blobTreeType              = "blob"
	tagObjectType             = "tag"
	commitObjectType          = "commit"
	maxRepositoryTreeEntries  = 10000
	maxRepositoryPathSegments = 32
	maxTagDereferenceObjects  = 16
	pathSeparator             = "/"
)

func (o *operation) resolve(ctx context.Context, requestedRef string) (skillapp.ResolvedSnapshot, error) {
	owner := o.repository.Owner
	name := o.repository.Name
	var commitID string
	var resolvedRef string
	var err error
	switch {
	case requestedRef == "":
		var branch string
		branch, err = o.defaultBranch(ctx)
		if err != nil {
			return skillapp.ResolvedSnapshot{}, err
		}
		resolvedRef = refHeadsPrefix + branch
		commitID, err = o.resolveReference(ctx, refHeadsLookupPrefix+branch, resolvedRef)
	case skilldomain.ExactCommitRef(requestedRef):
		commitID = requestedRef
		resolvedRef = requestedRef
	case strings.HasPrefix(requestedRef, refHeadsPrefix) || strings.HasPrefix(requestedRef, refTagsPrefix):
		resolvedRef = requestedRef
		commitID, err = o.resolveReference(ctx, strings.TrimPrefix(requestedRef, refsPrefix), resolvedRef)
	case strings.HasPrefix(requestedRef, refsPrefix):
		return skillapp.ResolvedSnapshot{}, skillapp.ErrAcquisitionInvalid
	default:
		resolvedRef = refHeadsPrefix + requestedRef
		commitID, err = o.resolveReference(ctx, refHeadsLookupPrefix+requestedRef, resolvedRef)
		if errors.Is(err, skillapp.ErrAcquisitionNotFound) {
			resolvedRef = refTagsPrefix + requestedRef
			commitID, err = o.resolveReference(ctx, refTagsLookupPrefix+requestedRef, resolvedRef)
		}
	}
	if err != nil {
		return skillapp.ResolvedSnapshot{}, err
	}
	treeID, commitSHA, err := o.commitTree(ctx, owner, name, commitID)
	if err != nil {
		return skillapp.ResolvedSnapshot{}, err
	}
	entries, err := o.treeEntries(ctx, owner, name, treeID)
	if err != nil {
		return skillapp.ResolvedSnapshot{}, err
	}
	return skillapp.ResolvedSnapshot{
		Commit:      commitSHA,
		TreeID:      treeID,
		ResolvedRef: resolvedRef,
		Entries:     entries,
	}, nil
}

func (o *operation) defaultBranch(ctx context.Context) (string, error) {
	var repository *gogithub.Repository
	err := o.call(ctx, func(requestCtx context.Context) error {
		var requestErr error
		repository, _, requestErr = o.client.Repositories.Get(requestCtx, o.repository.Owner, o.repository.Name)
		return requestErr
	})
	if err != nil {
		return "", err
	}
	if repository == nil {
		return "", skillapp.ErrAcquisitionMalformed
	}
	branch := repository.GetDefaultBranch()
	if branch == "" || !skilldomain.ValidRefSelector(refHeadsPrefix+branch) {
		return "", skillapp.ErrAcquisitionMalformed
	}
	return branch, nil
}

func (o *operation) resolveReference(ctx context.Context, lookupRef, expectedFullRef string) (string, error) {
	var reference *gogithub.Reference
	err := o.call(ctx, func(requestCtx context.Context) error {
		var requestErr error
		reference, _, requestErr = o.client.Git.GetRef(requestCtx, o.repository.Owner, o.repository.Name, lookupRef)
		return requestErr
	})
	if err != nil {
		return "", err
	}
	if reference == nil {
		return "", skillapp.ErrAcquisitionMalformed
	}
	if returned := reference.GetRef(); returned != "" && returned != expectedFullRef {
		return "", skillapp.ErrAcquisitionMalformed
	}
	return o.commitFromObject(ctx, reference.Object)
}

func (o *operation) commitFromObject(ctx context.Context, object *gogithub.GitObject) (string, error) {
	if object == nil {
		return "", skillapp.ErrAcquisitionMalformed
	}
	sha := object.GetSHA()
	if !skilldomain.CommitID(sha) {
		return "", skillapp.ErrAcquisitionMalformed
	}
	switch object.GetType() {
	case commitObjectType:
		return sha, nil
	case tagObjectType:
		return o.dereferenceTag(ctx, sha)
	default:
		return "", skillapp.ErrAcquisitionMalformed
	}
}

func (o *operation) dereferenceTag(ctx context.Context, sha string) (string, error) {
	current := sha
	for depth := 0; depth < maxTagDereferenceObjects; depth++ {
		var tag *gogithub.Tag
		err := o.call(ctx, func(requestCtx context.Context) error {
			var requestErr error
			tag, _, requestErr = o.client.Git.GetTag(requestCtx, o.repository.Owner, o.repository.Name, current)
			return requestErr
		})
		if err != nil {
			return "", err
		}
		if tag == nil || tag.Object == nil {
			return "", skillapp.ErrAcquisitionMalformed
		}
		nextSHA := tag.Object.GetSHA()
		if !skilldomain.CommitID(nextSHA) {
			return "", skillapp.ErrAcquisitionMalformed
		}
		switch tag.Object.GetType() {
		case commitObjectType:
			return nextSHA, nil
		case tagObjectType:
			current = nextSHA
		default:
			return "", skillapp.ErrAcquisitionMalformed
		}
	}
	return "", skillapp.ErrAcquisitionLimits
}

func (o *operation) commitTree(ctx context.Context, owner, name, commitID string) (string, string, error) {
	var commit *gogithub.Commit
	err := o.call(ctx, func(requestCtx context.Context) error {
		var requestErr error
		commit, _, requestErr = o.client.Git.GetCommit(requestCtx, owner, name, commitID)
		return requestErr
	})
	if err != nil {
		return "", "", err
	}
	if commit == nil || commit.Tree == nil {
		return "", "", skillapp.ErrAcquisitionMalformed
	}
	commitSHA := commit.GetSHA()
	if commitSHA != commitID || !skilldomain.CommitID(commitSHA) {
		return "", "", skillapp.ErrAcquisitionMalformed
	}
	treeSHA := commit.Tree.GetSHA()
	if !skilldomain.CommitID(treeSHA) {
		return "", "", skillapp.ErrAcquisitionMalformed
	}
	return treeSHA, commitSHA, nil
}

func (o *operation) treeEntries(ctx context.Context, owner, name, treeID string) ([]skillapp.SnapshotEntry, error) {
	var tree *gogithub.Tree
	err := o.call(ctx, func(requestCtx context.Context) error {
		var requestErr error
		tree, _, requestErr = o.client.Git.GetTree(requestCtx, owner, name, treeID, true)
		return requestErr
	})
	if err != nil {
		return nil, err
	}
	if tree == nil {
		return nil, skillapp.ErrAcquisitionMalformed
	}
	if tree.Truncated != nil && *tree.Truncated {
		return nil, skillapp.ErrAcquisitionLimits
	}
	if len(tree.Entries) > maxRepositoryTreeEntries {
		return nil, skillapp.ErrAcquisitionLimits
	}
	seen := make(map[string]bool, len(tree.Entries))
	entries := make([]skillapp.SnapshotEntry, 0, len(tree.Entries))
	for _, item := range tree.Entries {
		if item == nil {
			return nil, skillapp.ErrAcquisitionMalformed
		}
		path := item.GetPath()
		if !skilldomain.ValidResourcePath(path) || seen[path] {
			return nil, skillapp.ErrAcquisitionMalformed
		}
		seen[path] = true
		if strings.Count(path, pathSeparator)+1 > maxRepositoryPathSegments {
			return nil, skillapp.ErrAcquisitionLimits
		}
		mode := item.GetMode()
		entryType := item.GetType()
		if mode == "" || entryType == "" {
			return nil, skillapp.ErrAcquisitionMalformed
		}
		if entryType == directoryTreeType && mode == directoryTreeMode {
			continue
		}
		entry, valid := parseTreeEntry(item, path, mode, entryType)
		if !valid {
			return nil, skillapp.ErrAcquisitionMalformed
		}
		entries = append(entries, entry)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, nil
}

func parseTreeEntry(item *gogithub.TreeEntry, path, mode, entryType string) (skillapp.SnapshotEntry, bool) {
	entry := skillapp.SnapshotEntry{Path: path}
	switch {
	case entryType == blobTreeType && (mode == regularBlobMode || mode == executableBlobMode):
		entry.Kind = skillapp.EntryRegular
		if mode == executableBlobMode {
			entry.Kind = skillapp.EntryExecutable
		}
		sha := item.GetSHA()
		if !skilldomain.CommitID(sha) || item.Size == nil || *item.Size < 0 {
			return skillapp.SnapshotEntry{}, false
		}
		entry.BlobID = sha
		entry.Size = int64(*item.Size)
		return entry, true
	case entryType == blobTreeType && mode == symlinkBlobMode:
		entry.Kind = skillapp.EntrySymlink
		if skilldomain.CommitID(item.GetSHA()) {
			entry.BlobID = item.GetSHA()
		}
		if item.Size != nil && *item.Size >= 0 {
			entry.Size = int64(*item.Size)
		}
		return entry, true
	case entryType == gitlinkType && mode == gitlinkMode:
		entry.Kind = skillapp.EntryGitlink
		if skilldomain.CommitID(item.GetSHA()) {
			entry.BlobID = item.GetSHA()
		}
		return entry, true
	default:
		entry.Kind = skillapp.EntrySpecial
		if skilldomain.CommitID(item.GetSHA()) {
			entry.BlobID = item.GetSHA()
		}
		return entry, true
	}
}
