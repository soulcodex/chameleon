package skill

import "github.com/soulcodex/chameleon/internal/domain/harness"

const (
	profileStagingFolder = "skill-profiles"
	profileSkillsFolder  = "skills"
)

// ProfileStagePaths are the derived harness-relative paths for one selected profile stage.
type ProfileStagePaths struct {
	StateFolder  harness.ResourcePath
	ProfilesRoot harness.ResourcePath
	ProfileRoot  harness.ResourcePath
	SkillsRoot   harness.ResourcePath
	ReceiptPath  harness.ResourcePath
}

// StageProfilePaths resolves the configured state folder once into derived profile stage paths.
func StageProfilePaths(state harness.Folder, profile harness.PortableID) ProfileStagePaths {
	profilesRoot := harness.ResolveResource(state, harness.RelativePath(profileStagingFolder))
	profileRoot := harness.JoinResource(profilesRoot, harness.RelativePath(string(profile)))
	skillsRoot := harness.JoinResource(profileRoot, harness.RelativePath(profileSkillsFolder))
	receiptPath := harness.JoinResource(profileRoot, harness.RelativePath(OwnershipFileName))
	return ProfileStagePaths{
		StateFolder:  harness.ResourcePath(state),
		ProfilesRoot: profilesRoot,
		ProfileRoot:  profileRoot,
		SkillsRoot:   skillsRoot,
		ReceiptPath:  receiptPath,
	}
}

// Target resolves one selected flat skill target path under the staged skills root.
func (p ProfileStagePaths) Target(id harness.PortableID) harness.ResourcePath {
	return harness.JoinResource(p.SkillsRoot, harness.RelativePath(string(id)))
}
