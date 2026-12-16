package router_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	domainrouting "github.com/soulcodex/chameleon/internal/domain/routing"
)

const (
	testAntiSlopLink = "[rules/anti-slop.md](rules/anti-slop.md)"
	testStartMarker  = "<!-- chameleon:router:start -->"
	testEndMarker    = "<!-- chameleon:router:end -->"
)

func fixturePlan() domainrouting.Plan {
	return domainrouting.Plan{Entries: []domainrouting.Entry{
		{
			Path:        "rules/anti-slop.md",
			Description: "Direct | concise\\prose\twith\nspaces",
			When:        []string{"Writing prose", "Reviewing"},
			Unless:      []string{},
		},
		{
			Path:        "rules/ddd/go.md",
			Description: "Go design",
			When:        []string{"Changing packages"},
			Unless:      []string{"Reading legacy code"},
		},
	}}
}

func TestRenderTableEscapesCellsAndLinksRelativePoints(t *testing.T) {
	renderer := router.New()
	data := string(renderer.RenderRouterFile(fixturePlan(), "\n"))
	if !strings.HasPrefix(data, "# Chameleon Router\n") || !strings.Contains(data, "| Path | Description | When | Unless |") {
		t.Fatalf("router file header missing:\n%s", data)
	}
	if !strings.Contains(data, testAntiSlopLink) ||
		!strings.Contains(data, `[rules/ddd/go.md](rules/ddd/go.md)`) {
		t.Fatalf("relative router links missing:\n%s", data)
	}
	if !strings.Contains(data, `Direct \| concise\\prose with spaces`) {
		t.Fatalf("metadata was not normalized and escaped:\n%s", data)
	}
	if !strings.Contains(data, "| none |") {
		t.Fatalf("empty unless should render none:\n%s", data)
	}
	if strings.Contains(data, "unless\t") {
		t.Fatalf("raw tab leaked into table:\n%s", data)
	}
	rows := strings.Split(data, "\n")
	if len(rows) < 6 {
		t.Fatalf("expected header, separator and two rows, got %d lines", len(rows))
	}
	if !strings.Contains(data, "Writing prose, Reviewing") || !strings.Contains(data, "Reading legacy code") {
		t.Fatalf("applicability cells missing:\n%s", data)
	}
}

func TestRenderRouterFileHonorsLineEnding(t *testing.T) {
	data := string(router.New().RenderRouterFile(domainrouting.Plan{}, "\r\n"))
	if !strings.HasSuffix(data, "\r\n") || strings.Contains(strings.ReplaceAll(data, "\r\n", ""), "\n") {
		t.Fatalf("router file did not use CRLF consistently: %q", data)
	}
	if !strings.Contains(data, "| Path | Description | When | Unless |\r\n") {
		t.Fatalf("CRLF table header missing: %q", data)
	}
}

func TestRenderAgentsPreservesOutsideBytesAndIsIdempotent(t *testing.T) {
	renderer := router.New()
	existing := []byte("user prefix\r\nsecond line\r\n")
	missing := false
	mode := harness.RouterFile
	plan := fixturePlan()
	first := renderer.RenderAgents(existing, missing, mode, plan, renderer.LineEnding(existing))
	if !bytes.HasPrefix(first, existing) {
		t.Fatalf("existing prefix bytes changed: %q", first)
	}
	if bytes.Count(first, []byte(testStartMarker)) != 1 ||
		bytes.Count(first, []byte(testEndMarker)) != 1 {
		t.Fatalf("expected one owned AGENTS section: %q", first)
	}
	section := renderer.ParseAgentsSection(first)
	if section.Malformed || !section.Present || section.Mode != harness.RouterFile || len(section.Digest) != 64 {
		t.Fatalf("ownership = %#v", section)
	}
	second := renderer.RenderAgents(first, false, mode, plan, renderer.LineEnding(first))
	if !bytes.Equal(first, second) {
		t.Fatalf("repeat render changed AGENTS bytes:\nfirst=%q\nsecond=%q", first, second)
	}
	if !strings.Contains(string(first), "\r\n") {
		t.Fatalf("expected CRLF section in CRLF file: %q", first)
	}
	if strings.Contains(string(first), "Direct | concise") {
		t.Fatalf("inline rendering should not happen in file mode: %q", first)
	}
	withSuffix := append(append([]byte(nil), first...), []byte("TAIL_SENTINEL\r\n")...)
	updated := renderer.RenderAgents(withSuffix, false, mode, domainrouting.Plan{}, renderer.LineEnding(withSuffix))
	if !bytes.HasPrefix(updated, existing) || !bytes.HasSuffix(updated, []byte("\r\nTAIL_SENTINEL\r\n")) {
		t.Fatalf("outside prefix or suffix bytes changed:\n%q", updated)
	}
	if bytes.Count(updated, []byte(testStartMarker)) != 1 {
		t.Fatalf("update duplicated section:\n%q", updated)
	}
}

func TestRenderAgentsInlineDigestAndModeSwitchSingleSection(t *testing.T) {
	renderer := router.New()
	plan := fixturePlan()
	inlineMode := harness.RouterInline
	existing := []byte("HEADER\r\n")
	first := renderer.RenderAgents(existing, false, inlineMode, plan, renderer.LineEnding(existing))
	section := renderer.ParseAgentsSection(first)
	if section.Malformed || section.Mode != inlineMode || len(section.Digest) != 64 {
		t.Fatalf("inline ownership = %#v", section)
	}
	if !strings.Contains(string(first), testAntiSlopLink) ||
		!strings.Contains(string(first), "Writing prose, Reviewing") {
		t.Fatalf("inline table missing:\n%s", first)
	}
	fileMode := harness.RouterFile
	switchBack := renderer.RenderAgents(first, false, fileMode, plan, renderer.LineEnding(first))
	if bytes.Count(switchBack, []byte(testStartMarker)) != 1 ||
		bytes.Count(switchBack, []byte(testEndMarker)) != 1 {
		t.Fatalf("mode switch duplicated section:\n%s", switchBack)
	}
	if !bytes.HasPrefix(switchBack, existing) {
		t.Fatalf("mode switch changed outside prefix: %q", switchBack)
	}
	section = renderer.ParseAgentsSection(switchBack)
	if section.Malformed || section.Mode != harness.RouterFile {
		t.Fatalf("file ownership after switch = %#v", section)
	}
	routerFile := renderer.RenderRouterFile(plan, renderer.LineEnding(first))
	sum := sha256.Sum256(routerFile)
	if section.Digest != hex.EncodeToString(sum[:]) {
		t.Fatalf("file digest = %q, want router sha256", section.Digest)
	}
	if strings.Contains(string(switchBack), testAntiSlopLink) {
		t.Fatalf("file mode section still embedded table:\n%s", switchBack)
	}
}

func TestRenderMinimalMissingAgentsAndMalformedMarkers(t *testing.T) {
	renderer := router.New()
	minimal := renderer.RenderAgents(nil, true, harness.RouterFile, domainrouting.Plan{}, "\n")
	if !strings.HasPrefix(string(minimal), "# AGENTS\n\n<!-- chameleon:router:start -->") {
		t.Fatalf("minimal AGENTS unexpected: %q", minimal)
	}
	if strings.Contains(string(minimal), "You are ") {
		t.Fatalf("minimal AGENTS invented a prompt: %q", minimal)
	}
	noSection := renderer.ParseAgentsSection([]byte("# Existing instructions\n"))
	if noSection.Present || noSection.Malformed {
		t.Fatalf("no section parse = %#v", noSection)
	}
	malformed := [][]byte{
		[]byte("<!-- chameleon:router:start -->\nbody\n"),
		[]byte("<!-- chameleon:router:start -->\n<!-- chameleon:router:start -->\n<!-- chameleon:router:end -->\n"),
		[]byte("<!-- chameleon:router:end -->\n<!-- chameleon:router:start -->\n"),
		[]byte("<!-- chameleon:router:start --> x\n<!-- chameleon:router:end -->\n"),
		[]byte("<!-- chameleon:router:start -->\n<!-- chameleon:router:mode: file -->\n<!-- chameleon:router:end -->\n"),
		[]byte("<!-- chameleon:router:start -->\n<!-- chameleon:router:mode: other -->\n<!-- chameleon:router:digest: sha256:" + strings.Repeat("a", 64) + " -->\n<!-- chameleon:router:end -->\n"),
		[]byte("<!-- chameleon:router:start -->\n<!-- chameleon:router:mode: file -->\n<!-- chameleon:router:mode: inline -->\n<!-- chameleon:router:digest: sha256:" + strings.Repeat("a", 64) + " -->\n<!-- chameleon:router:end -->\n"),
	}
	for index, data := range malformed {
		if section := renderer.ParseAgentsSection(data); !section.Malformed {
			t.Fatalf("malformed case %d parse = %#v", index, section)
		}
	}
}

var _ initialize.Renderer = router.New()
