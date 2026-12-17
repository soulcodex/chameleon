package router_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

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
	assert.True(t, strings.HasPrefix(data, "# Chameleon Router\n"))
	assert.Contains(t, data, "| Path | Description | When | Unless |")
	assert.Contains(t, data, testAntiSlopLink)
	assert.Contains(t, data, `[rules/ddd/go.md](rules/ddd/go.md)`)
	assert.Contains(t, data, `Direct \| concise\\prose with spaces`)
	assert.Contains(t, data, "| none |")
	assert.NotContains(t, data, "unless\t")
	rows := strings.Split(data, "\n")
	assert.GreaterOrEqual(t, len(rows), 6)
	assert.Contains(t, data, "Writing prose, Reviewing")
	assert.Contains(t, data, "Reading legacy code")
}

func TestRenderRouterFileHonorsLineEnding(t *testing.T) {
	data := string(router.New().RenderRouterFile(domainrouting.Plan{}, "\r\n"))
	assert.True(t, strings.HasSuffix(data, "\r\n"))
	assert.NotContains(t, strings.ReplaceAll(data, "\r\n", ""), "\n")
	assert.Contains(t, data, "| Path | Description | When | Unless |\r\n")
}

func TestRenderAgentsPreservesOutsideBytesAndIsIdempotent(t *testing.T) {
	renderer := router.New()
	existing := []byte("user prefix\r\nsecond line\r\n")
	missing := false
	mode := harness.RouterFile
	plan := fixturePlan()
	first := renderer.RenderAgents(existing, missing, mode, plan, renderer.LineEnding(existing))
	assert.True(t, bytes.HasPrefix(first, existing), "existing prefix bytes changed: %q", first)
	assert.Equal(t, 1, bytes.Count(first, []byte(testStartMarker)))
	assert.Equal(t, 1, bytes.Count(first, []byte(testEndMarker)))
	section := renderer.ParseAgentsSection(first)
	assert.False(t, section.Malformed)
	assert.True(t, section.Present)
	assert.Equal(t, harness.RouterFile, section.Mode)
	assert.Len(t, section.Digest, 64)
	second := renderer.RenderAgents(first, false, mode, plan, renderer.LineEnding(first))
	assert.True(t, bytes.Equal(first, second), "repeat render changed AGENTS bytes")
	assert.Contains(t, string(first), "\r\n")
	assert.NotContains(t, string(first), "Direct | concise")
	withSuffix := append(append([]byte(nil), first...), []byte("TAIL_SENTINEL\r\n")...)
	updated := renderer.RenderAgents(withSuffix, false, mode, domainrouting.Plan{}, renderer.LineEnding(withSuffix))
	assert.True(t, bytes.HasPrefix(updated, existing), "outside prefix changed")
	assert.True(t, bytes.HasSuffix(updated, []byte("\r\nTAIL_SENTINEL\r\n")), "outside suffix changed")
	assert.Equal(t, 1, bytes.Count(updated, []byte(testStartMarker)))
}

func TestRenderAgentsInlineDigestAndModeSwitchSingleSection(t *testing.T) {
	renderer := router.New()
	plan := fixturePlan()
	inlineMode := harness.RouterInline
	existing := []byte("HEADER\r\n")
	first := renderer.RenderAgents(existing, false, inlineMode, plan, renderer.LineEnding(existing))
	section := renderer.ParseAgentsSection(first)
	assert.False(t, section.Malformed)
	assert.Equal(t, inlineMode, section.Mode)
	assert.Len(t, section.Digest, 64)
	assert.Contains(t, string(first), testAntiSlopLink)
	assert.Contains(t, string(first), "Writing prose, Reviewing")
	fileMode := harness.RouterFile
	switchBack := renderer.RenderAgents(first, false, fileMode, plan, renderer.LineEnding(first))
	assert.Equal(t, 1, bytes.Count(switchBack, []byte(testStartMarker)))
	assert.Equal(t, 1, bytes.Count(switchBack, []byte(testEndMarker)))
	assert.True(t, bytes.HasPrefix(switchBack, existing))
	section = renderer.ParseAgentsSection(switchBack)
	assert.False(t, section.Malformed)
	assert.Equal(t, harness.RouterFile, section.Mode)
	routerFile := renderer.RenderRouterFile(plan, renderer.LineEnding(first))
	sum := sha256.Sum256(routerFile)
	assert.Equal(t, hex.EncodeToString(sum[:]), section.Digest)
	assert.NotContains(t, string(switchBack), testAntiSlopLink)
}

func TestRenderMinimalMissingAgentsAndMalformedMarkers(t *testing.T) {
	renderer := router.New()
	minimal := renderer.RenderAgents(nil, true, harness.RouterFile, domainrouting.Plan{}, "\n")
	assert.True(t, strings.HasPrefix(string(minimal), "# AGENTS\n\n<!-- chameleon:router:start -->"))
	assert.NotContains(t, string(minimal), "You are ")
	noSection := renderer.ParseAgentsSection([]byte("# Existing instructions\n"))
	assert.False(t, noSection.Present)
	assert.False(t, noSection.Malformed)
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
		section := renderer.ParseAgentsSection(data)
		assert.True(t, section.Malformed, "malformed case %d parse = %#v", index, section)
	}
}

var _ initialize.Renderer = router.New()
