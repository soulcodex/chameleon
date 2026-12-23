package skill_test

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	fixtureDefaultRef         = "refs/heads/main"
	fixtureDefaultRefLine     = "ref: refs/heads/main"
	fixtureDefaultBranchJSON  = `{"default_branch":"main"}`
	fixtureInstalledDir       = "skills/shared/remote-review"
	fixtureInstalledSkillPath = "skills/shared/remote-review/SKILL.md"
	fixtureLocalSkillPath     = "skills/shared/local-review/SKILL.md"
	fixtureLocalData          = "local data\n"
	fixtureSkillSourcePath    = "skill-src/SKILL.md"
	fixtureCLISkillCommand    = "skill"
	fixtureCLIInstallCommand  = "install"
	fixtureSkillMapKey        = "skill"
	fixtureKeyDefaultBranch   = "default_branch"
	fixtureDefaultBranch      = "main"
	fixtureKeyTruncated       = "truncated"
	fixtureTempDirEnv         = "TMPDIR"
	fixtureToolPath           = "bin/tool.sh"
	fixtureSkillsFolder       = "skills"
	fixtureKeyObject          = "object"
	fixtureKeyRef             = "ref"
	fixtureKeyType            = "type"
	fixtureKeyPath            = "path"
	fixtureKeyMode            = "mode"
	fixtureKeySHA             = "sha"
	fixtureKeySize            = "size"
	fixtureKeyTree            = "tree"
	fixtureKeyCommit          = "commit"
	fixtureJSONContentType    = "application/json"
	fixtureOctetContentType   = "application/octet-stream"
	fixtureAPIHost            = "api.github.com"
	fixtureOwnershipPath      = ".chameleon/skills-owned.json"
	fixtureOwnershipFile      = "skills-owned.json"
	fixtureStateDir           = ".chameleon"
	fixtureBlobKind           = "blob"
	fixtureSkillFileName      = "SKILL.md"
	fixtureCLIRootFlag        = "--root"
	fixtureAgentsPath         = "AGENTS.md"
	fixtureRouterPath         = "ROUTER.md"
	fixtureAgentsBody         = "# AGENTS\nkeep exact\n"
	fixtureRouterBody         = "router sentinel\n"
	fixtureAlphaName          = "alpha"
	fixtureBetaName           = "beta"
	fixtureAlphaSkillPath     = "alpha/SKILL.md"
	fixtureBetaSkillPath      = "beta/SKILL.md"
	fixtureAlphaData          = "alpha\n"
	fixtureBetaData           = "beta\n"
	fixtureLocalDescription   = "Local fixture"
	fixtureLocalBodyText      = "# Local body"
	fixtureLocalLockFragment  = `"id":"local-review"`
)

func expectedPayloadDigest(contentFiles []fixtureFile) string {
	ordered := append([]fixtureFile(nil), contentFiles...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	hasher := sha256.New()
	_, _ = hasher.Write([]byte("chameleon.skill.content.v1\x00"))
	var length [8]byte
	for _, file := range ordered {
		binary.BigEndian.PutUint64(length[:], uint64(len(file.Path)))
		_, _ = hasher.Write(length[:])
		_, _ = hasher.Write([]byte(file.Path))
		flag := byte(0)
		if file.Executable {
			flag = 1
		}
		_, _ = hasher.Write([]byte{flag})
		binary.BigEndian.PutUint64(length[:], uint64(len(file.Content)))
		_, _ = hasher.Write(length[:])
		_, _ = hasher.Write(file.Content)
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func expectedDeclarationDigest(scope, id, skillPath, ref, destination string) string {
	type source struct {
		Type         string `json:"type"`
		Repository   string `json:"repository"`
		SkillPath    string `json:"skill_path"`
		RequestedRef string `json:"requested_ref"`
	}
	type record struct {
		Scope       string `json:"scope"`
		ID          string `json:"id"`
		Source      source `json:"source"`
		Destination string `json:"destination"`
	}
	encoded, err := json.Marshal(record{
		Scope: scope, ID: id, Destination: destination,
		Source: source{Type: "git", Repository: fixtureRepoURL, SkillPath: skillPath, RequestedRef: ref},
	})
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:])
}

func assertScratchClean(t *testing.T) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(os.Getenv(fixtureTempDirEnv), "chameleon-skills-*"))
	require.NoError(t, err)
	require.Empty(t, matches, "acquisition scratch was not cleaned")
}

func relativePayloadFiles(prefix string, files []fixtureFile) []fixtureFile {
	converted := make([]fixtureFile, 0, len(files))
	for _, file := range files {
		converted = append(converted, fixtureFile{
			Path:       strings.TrimPrefix(file.Path, prefix),
			Content:    file.Content,
			Executable: file.Executable,
		})
	}
	return converted
}
