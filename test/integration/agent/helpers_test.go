package agent_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	markdownadapter "github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testSchemaRef     = "0123456789abcdef0123456789abcdef01234567"
	testManifest      = "chameleon.yaml"
	testAgentsRoot    = "AGENTS.md"
	testRouterRoot    = "ROUTER.md"
	testHarnessDir    = "harness"
	testRolesFolder   = "roles"
	testRulesFolder   = "rules"
	testRoleID        = "custom-role"
	testActiveDesc    = "Coordinate release readiness."
	testActiveBody    = "Check the release checklist before tagging."
	testNestedAgent   = "team/shift-lead.md"
	testCustomEntry   = "custom-role.md"
	testDupRoleID     = "dup-role"
	testTeamDir       = "team"
	testTeamNotes     = "team/notes.md"
	testAddReport     = "Add() report=%#v err=%v"
	testDeleteReport  = "Delete() report=%#v err=%v"
	testSyncReport    = "Sync() report=%#v err=%v"
	testDuplicateCode = "agent.duplicate_id"
)

type testPresence struct{}

func (testPresence) Has(string) bool {
	return false
}

func testValidator(t *testing.T) *schema.Validator {
	t.Helper()
	validator, err := schema.NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
	return validator
}

func testAgentService(t *testing.T, cwd string) *agent.Service {
	t.Helper()
	validator := testValidator(t)
	mutator := filesystem.NewMutator(cwd, validator)
	return agent.NewService(
		mutator,
		manifestadapter.NewMembershipEditor(validator),
		markdownadapter.Parser{},
	)
}

func initTestHarness(t *testing.T, base, root string) {
	t.Helper()
	validator := testValidator(t)
	mutator := filesystem.NewMutator(base, validator)
	generator := manifestadapter.NewGenerator(testSchemaRef, validator)
	service := initialize.NewService(mutator, generator, router.New())
	report, err := service.Init(context.Background(), initialize.Request{
		Selection: initialize.RootSelection{Explicit: true, Path: root},
	})
	if err != nil || report.HasConflicts() {
		t.Fatalf("Init() report=%#v err=%v", report, err)
	}
}

func manifestText(agentsFolder string, agentEntries ...string) string {
	var builder strings.Builder
	builder.WriteString("# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/" + testSchemaRef + "/schemas/chameleon.schema.json\n")
	builder.WriteString("api_version: chameleon.soulcodex.link/v1alpha\n")
	builder.WriteString("markdown:\n  max_lines: 300\n")
	builder.WriteString("router:\n  mode: file\n")
	builder.WriteString("locations:\n")
	builder.WriteString("  rules:\n    folder: " + testRulesFolder + "\n    entries: []\n")
	builder.WriteString("  agents:\n    folder: " + agentsFolder + "\n")
	if len(agentEntries) == 0 {
		builder.WriteString("    entries: []\n")
	} else {
		builder.WriteString("    entries:\n")
		for _, entry := range agentEntries {
			builder.WriteString("      - path: " + entry + "\n")
		}
	}
	builder.WriteString("mcp:\n  servers: []\n")
	return builder.String()
}

func writeManifest(t *testing.T, root, agentsFolder string, agentEntries ...string) string {
	t.Helper()
	content := manifestText(agentsFolder, agentEntries...)
	writeTestFile(t, root, testManifest, content)
	return content
}

func activeAgent(id, description, body string) string {
	return "---\ntype: Agent\nid: " + id + "\nstatus: stable\ndescription: " + description + "\n---\n" + body + "\n"
}

func draftAgent(id string) string {
	return "---\ntype: Agent\nid: " + id + "\nstatus: draft\n---\nDraft body.\n"
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func readTestFile(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func treeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		info, infoErr := entry.Info()
		if infoErr != nil {
			return infoErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, linkErr := os.Readlink(path)
			if linkErr != nil {
				return linkErr
			}
			snapshot[rel] = "symlink:" + target
			return nil
		}
		if entry.IsDir() {
			snapshot[rel] = "dir:" + info.Mode().Perm().String()
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		snapshot[rel] = info.Mode().Type().String() + ":" + info.Mode().Perm().String() + ":" + string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot %s: %v", root, err)
	}
	return snapshot
}

func validateManifest(t *testing.T, validator *schema.Validator, data string) (harness.Manifest, []diagnostic.Diagnostic) {
	t.Helper()
	node, parseFindings := yaml.Parse([]byte(data), testManifest)
	if len(parseFindings) > 0 {
		t.Fatalf("Parse() findings = %#v", parseFindings)
	}
	projection, projectionFindings := yaml.ProjectJSON(node, testManifest)
	if len(projectionFindings) > 0 {
		t.Fatalf("ProjectJSON() findings = %#v", projectionFindings)
	}
	manifest, findings, err := manifestadapter.Parse(projection, testManifest, validator)
	if err != nil {
		t.Fatalf("manifest.Parse() error = %v", err)
	}
	return manifest, findings
}

func entryStrings(entries []harness.RelativePath) []string {
	result := make([]string, 0, len(entries))
	for _, entry := range entries {
		result = append(result, string(entry))
	}
	sort.Strings(result)
	return result
}

func hasConflictCode(conflicts []diagnostic.Diagnostic, code string) bool {
	for _, conflict := range conflicts {
		if conflict.Code == code {
			return true
		}
	}
	return false
}
