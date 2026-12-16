package harness_test

import (
	"testing"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestTypedSkillPathResolutionUsesOneRoot(t *testing.T) {
	skills := harness.SkillLocations{
		Folder: "skill-store",
		Scopes: map[harness.PortableID]harness.RelativePath{
			"team": "team-root",
		},
	}
	local := harness.SkillEntry{
		ID:    "local-skill",
		Scope: "team",
		Source: harness.SkillSource{
			Kind: harness.SkillSourceLocal,
			Path: "bundle",
		},
	}
	sourcePath, ok := skills.LocalSourcePath(local)
	if !ok || sourcePath != "skill-store/team-root/bundle" {
		t.Fatalf("LocalSourcePath() = (%q, %v), want custom scope source path", sourcePath, ok)
	}
	destination, ok := skills.DestinationPath(local)
	if !ok || destination != "skill-store/team-root/local-skill" {
		t.Fatalf("DestinationPath() = (%q, %v), want default scope/id destination", destination, ok)
	}
	explicit := harness.RelativePath("installed/copy")
	local.Destination = &explicit
	destination, ok = skills.DestinationPath(local)
	if !ok || destination != "skill-store/team-root/installed/copy" {
		t.Fatalf("DestinationPath() explicit = (%q, %v)", destination, ok)
	}
	remote := local
	remote.Source.Kind = harness.SkillSourceGit
	if _, ok := skills.LocalSourcePath(remote); ok {
		t.Fatal("git skill source resolved as a local harness source")
	}
	remote.Scope = "missing"
	if _, ok := skills.ScopeRootPath(remote.Scope); ok {
		t.Fatal("undeclared scope resolved")
	}
	if _, ok := skills.DestinationPath(remote); ok {
		t.Fatal("undeclared scope destination resolved")
	}
}

func TestFolderGrammarRejectsTraversalAndAmbiguousDots(t *testing.T) {
	valid := []string{"rules", "agents.v1", ".chameleon", "a_b-c"}
	for _, raw := range valid {
		if _, err := harness.ParseFolder(raw); err != nil {
			t.Fatalf("ParseFolder(%q) error = %v, want valid", raw, err)
		}
	}
	invalid := []string{"", ".", "..", "Rules", "a..b", "a.", "a/b", "index.md", "log.md", ".1"}
	for _, raw := range invalid {
		if _, err := harness.ParseFolder(raw); err == nil {
			t.Fatalf("ParseFolder(%q) succeeded, want invalid", raw)
		}
	}
}
