package routing_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	markdownadapter "github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	testSchemaRef          = "0123456789abcdef0123456789abcdef01234567"
	testManifestName       = "chameleon.yaml"
	testAgentsName         = "AGENTS.md"
	testRouterName         = "ROUTER.md"
	testHarnessDir         = "harness"
	testRulesFolder        = "rules"
	testGuidanceFolder     = "guidance"
	testActiveFileName     = "active.md"
	testManifestAPI        = "api_version: chameleon.soulcodex.link/v1alpha\n"
	testStartMarker        = "<!-- chameleon:router:start -->"
	testEndMarker          = "<!-- chameleon:router:end -->"
	testEscapedDescription = "Direct \\| writing"
	testRouterModifiedCode = "init.router_modified"
	testActiveRule         = "---\ntype: Guidance\nstatus: stable\ndescription: Direct | writing\n" +
		"x-chameleon-when:\n  - Writing prose\n  - Reviewing\nx-chameleon-unless: []\n---\nACTIVE_BODY_SENTINEL\n"
	testNestedRule = "---\ntype: Guidance\nstatus: stable\ndescription: Nested guidance\n" +
		"x-chameleon-when: [Changing packages]\nx-chameleon-unless: [Deploying]\n---\nNESTED_BODY_SENTINEL\n"
	testDraftRule = "---\ntype: Guidance\nstatus: draft\ndescription: Draft guidance\n" +
		"x-chameleon-when: [Draft task]\nx-chameleon-unless: []\n---\nDRAFT_BODY_SENTINEL\n"
	testFileMode           = "file"
	testInlineMode         = "inline"
	testNullBudget         = "null"
	testBudgetLimit        = "300"
	testActiveBodySentinel = "ACTIVE_BODY_SENTINEL"
)

type testPresence struct{}

func (testPresence) Has(string) bool {
	return false
}

func testValidator(t *testing.T) *schema.Validator {
	t.Helper()
	validator, err := schema.NewValidator()
	require.NoError(t, err)
	return validator
}

func testRuleService(t *testing.T, base string) *rule.Service {
	t.Helper()
	validator := testValidator(t)
	mutator := filesystem.NewMutator(base, validator)
	return rule.NewService(
		mutator,
		manifestadapter.NewMembershipEditor(validator),
		markdownadapter.Parser{},
		initialize.NewRoutingPlanner(router.New()),
	)
}

func initRoutingHarness(t *testing.T, base, root string, inline bool) {
	t.Helper()
	validator := testValidator(t)
	service := initialize.NewService(
		filesystem.NewMutator(base, validator),
		manifestadapter.NewGenerator(testSchemaRef, validator),
		router.New(),
	)
	report, err := service.Init(context.Background(), initialize.Request{
		Selection:      initialize.RootSelection{Explicit: true, Path: root},
		OmitRouterFile: inline,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "Init() report=%#v", report)
}

func routingManifest(mode, folder, maxLines string, entries ...string) string {
	var builder strings.Builder
	builder.WriteString("# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/" + testSchemaRef + "/schemas/chameleon.schema.json\n")
	builder.WriteString("# user manifest comment survives routing updates\n")
	builder.WriteString(testManifestAPI)
	builder.WriteString("markdown:\n  max_lines: " + maxLines + "\n")
	builder.WriteString("router:\n  mode: " + mode + "\n")
	builder.WriteString("locations:\n  rules:\n    folder: " + folder + "\n    entries:\n")
	for _, entry := range entries {
		builder.WriteString("      - path: " + entry + "\n")
	}
	builder.WriteString("mcp:\n  servers: []\n")
	return builder.String()
}

func writeTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func readTestFile(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	require.NoError(t, err)
	return string(data)
}

func runRoutingCheck(t *testing.T, base, root string) check.Report {
	t.Helper()
	validator := testValidator(t)
	report, err := check.New(filesystem.New(base, validator), testPresence{}, nil).Run(context.Background(), check.Request{
		Root: source.RootSelection{Explicit: true, Path: root},
	})
	require.NoError(t, err)
	return report
}

func treeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			snapshot[rel] = "symlink:" + target
			return nil
		}
		if entry.IsDir() {
			snapshot[rel] = "dir:" + info.Mode().Perm().String()
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot[rel] = info.Mode().Type().String() + ":" + info.Mode().Perm().String() + ":" + string(data)
		return nil
	})
	require.NoError(t, err)
	return snapshot
}
