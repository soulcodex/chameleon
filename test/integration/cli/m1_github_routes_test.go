package cli_test

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/stretchr/testify/require"
)

const (
	m1JSONContentType    = "application/json"
	m1OctetContentType   = "application/octet-stream"
	m1KeyDefaultBranch   = "default_branch"
	m1KeyRef             = "ref"
	m1KeyObject          = "object"
	m1KeyType            = "type"
	m1KeyCommit          = "commit"
	m1KeySHATree         = "sha"
	m1KeyTree            = "tree"
	m1KeyPath            = "path"
	m1KeyMode            = "mode"
	m1KeySize            = "size"
	m1KeyTruncated       = "truncated"
	m1TypeBlob           = "blob"
	m1RegularFileMode    = "100644"
	m1ExecutableFileMode = "100755"
)

type m1RepoFile struct {
	Path       string
	Content    []byte
	Executable bool
}

type m1Route struct {
	status      int
	body        []byte
	contentType string
}

type m1Request struct {
	method     string
	path       string
	host       string
	authorized bool
	secure     bool
	serverName string
	tlsVersion uint16
}

func (g *m1GitHubFixture) setRoute(path string, route m1Route) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.routes[path] = route
}

func (g *m1GitHubFixture) setJSON(path string, status int, value any) {
	body, err := json.Marshal(value)
	require.NoError(g.t, err)
	g.setRoute(path, m1Route{status: status, body: body, contentType: m1JSONContentType})
}

func (g *m1GitHubFixture) addCommit(commitID, treeID string, files []m1RepoFile) {
	entries := make([]map[string]any, 0, len(files))
	for _, file := range files {
		blobID := m1BlobID(file.Content)
		g.setRoute(m1BlobPrefix+blobID, m1Route{body: file.Content, contentType: m1OctetContentType})
		mode := m1RegularFileMode
		if file.Executable {
			mode = m1ExecutableFileMode
		}
		entries = append(entries, map[string]any{
			m1KeyPath: file.Path, m1KeyMode: mode, m1KeyType: m1TypeBlob,
			m1KeySHATree: blobID, m1KeySize: len(file.Content),
		})
	}
	g.setJSON(m1TreePrefix+treeID, http.StatusOK, map[string]any{
		m1KeySHATree: treeID, m1KeyTree: entries, m1KeyTruncated: false,
	})
	g.setJSON(m1CommitPrefix+commitID, http.StatusOK, map[string]any{
		m1KeySHATree: commitID, m1KeyTree: map[string]any{m1KeySHATree: treeID},
	})
}

func (g *m1GitHubFixture) setBranch(commitID string) {
	g.setJSON(m1RepoPrefix, http.StatusOK, map[string]any{m1KeyDefaultBranch: m1DefaultBranch})
	g.setJSON(m1RefPath, http.StatusOK, map[string]any{
		m1KeyRef: m1DefaultRef,
		m1KeyObject: map[string]any{
			m1KeyType: m1KeyCommit, m1KeySHATree: commitID,
		},
	})
}

func m1BlobID(content []byte) string {
	hasher := sha1.New()
	_, _ = fmt.Fprintf(hasher, "blob %d\x00", len(content))
	_, _ = hasher.Write(content)
	return hex.EncodeToString(hasher.Sum(nil))
}

func m1RemoteFilesA(script []byte) []m1RepoFile {
	return []m1RepoFile{
		{Path: m1RemoteSkillDir + "/" + skillQuerySkillFileName, Content: []byte(m1RemoteSkillABody)},
		{Path: m1RemoteSkillDir + "/" + m1RemoteDataRel, Content: []byte(m1RemoteDataA)},
		{Path: m1RemoteSkillDir + "/" + m1RemoteToolRel, Content: script, Executable: true},
		{Path: m1RemoteSkillDir + "/" + m1RemoteAssetRel, Content: []byte(m1RemoteBinary)},
		{Path: m1RemoteSkillDir + "/" + m1RemoteLegacyRel, Content: []byte(m1RemoteLegacy)},
	}
}

func m1RemoteFilesB(script []byte) []m1RepoFile {
	return []m1RepoFile{
		{Path: m1RemoteSkillDir + "/" + skillQuerySkillFileName, Content: []byte(m1RemoteSkillBBody)},
		{Path: m1RemoteSkillDir + "/" + m1RemoteDataRel, Content: []byte(m1RemoteDataB)},
		{Path: m1RemoteSkillDir + "/" + m1RemoteToolRel, Content: script, Executable: true},
		{Path: m1RemoteSkillDir + "/" + m1RemoteAssetRel, Content: []byte(m1RemoteBinary)},
	}
}
