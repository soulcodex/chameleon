package skill_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skill "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	evidenceScope            = "shared"
	evidenceAlphaID          = "alpha"
	evidenceBetaID           = "beta"
	evidenceGammaID          = "gamma"
	evidenceDeltaID          = "delta"
	evidenceAlphaPath        = "skills/shared/alpha"
	evidenceHashA            = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	evidenceHashB            = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	evidenceDeclMismatchCode = "lock.declaration_mismatch"
	evidenceEntryMissingCode = "lock.entry_missing"
	evidenceEntryOrphanCode  = "lock.entry_orphan"
	evidenceMissingLockCode  = "lock.missing"
	evidenceInvalidLockCode  = "lock.invalid"
	evidenceScanErrorCode    = "fixture.scan_error"
	evidenceScanWarningCode  = "fixture.scan_warning"
	evidenceFixtureFix       = "Fix the fixture evidence."
	evidenceScanErrorMessage = "Fixture scan error."
	evidenceScanWarningText  = "Fixture scan warning."
)

func TestEvidenceIndexPreservesOrderedFindingsAndDeclarationDeduplication(t *testing.T) {
	alpha := evidenceLocalEntry(evidenceAlphaID)
	beta := evidenceLocalEntry(evidenceBetaID)
	delta := evidenceLocalEntry(evidenceDeltaID)
	gamma := evidenceLocalEntry(evidenceGammaID)
	manifest := harness.DefaultManifest()
	manifest.Locations.Skills.Entries = []harness.SkillEntry{alpha, beta}
	state := skill.LockState{
		Present: true,
		Valid:   true,
		Lock: skill.Lock{SchemaVersion: skill.LockSchemaVersion, Entries: []skill.LockEntry{
			evidenceLocalLock(delta, evidenceHashA),
			evidenceLocalLock(alpha, evidenceHashB),
			evidenceLocalLock(gamma, evidenceHashA),
		}},
	}
	scanError := diagnostic.NewError(
		evidenceScanErrorCode, evidenceAlphaPath, diagnostic.Position{}, evidenceScanErrorMessage, evidenceFixtureFix,
	)
	scanWarning := diagnostic.NewWarning(
		evidenceScanWarningCode, evidenceAlphaPath, diagnostic.Position{}, evidenceScanWarningText, evidenceFixtureFix,
	)
	scans := []skill.EntryScan{
		{Entry: alpha, Findings: []diagnostic.Diagnostic{scanError, scanWarning}},
		{Entry: beta, Findings: []diagnostic.Diagnostic{scanError}},
	}

	index := skill.NewEvidenceIndex(manifest, state, scans)
	integrity := index.IntegrityFindings()
	require.Len(t, integrity, 4)
	assert.Equal(t, []string{
		evidenceDeclMismatchCode,
		evidenceEntryMissingCode,
		evidenceEntryOrphanCode,
		evidenceEntryOrphanCode,
	}, evidenceCodes(integrity))
	assert.Contains(t, integrity[0].Message, evidenceScope+"/"+evidenceAlphaID)
	assert.Contains(t, integrity[1].Message, evidenceScope+"/"+evidenceBetaID)
	assert.Contains(t, integrity[2].Message, evidenceScope+"/"+evidenceDeltaID)
	assert.Contains(t, integrity[3].Message, evidenceScope+"/"+evidenceGammaID)

	declaration := index.DeclarationFindings()
	require.Len(t, declaration, 5)
	assert.Equal(t, integrity, declaration[:4])
	assert.Equal(t, scanError, declaration[4])

	inspection := index.InspectEntry(alpha)
	assert.Equal(t, skill.EntryStale, inspection.Condition)
	assert.Equal(t, []string{
		evidenceDeclMismatchCode,
		evidenceScanErrorCode,
		evidenceScanWarningCode,
	}, evidenceCodes(inspection.Findings))
}

func TestEvidenceIndexKeepsAbsentInvalidAndResolveLockPoliciesDistinct(t *testing.T) {
	entry := evidenceLocalEntry(evidenceAlphaID)
	manifest := harness.DefaultManifest()
	manifest.Locations.Skills.Entries = []harness.SkillEntry{entry}
	scan := skill.EntryScan{
		Entry: entry, HarnessBase: evidenceAlphaPath, PayloadSHA256: evidenceHashA, DigestAvailable: true,
	}

	absent := skill.NewEvidenceIndex(manifest, skill.LockState{}, []skill.EntryScan{scan})
	absentInspection := absent.InspectEntry(entry)
	assert.Equal(t, skill.EntryUnlocked, absentInspection.Condition)
	assert.False(t, absentInspection.HasLockEntry)
	assert.Equal(t, []string{evidenceMissingLockCode}, evidenceCodes(absentInspection.Findings))
	assert.Equal(t, []string{evidenceMissingLockCode}, evidenceCodes(absent.IntegrityFindings()))
	assert.Equal(t, []string{evidenceMissingLockCode}, evidenceCodes(absent.DeclarationFindings()))
	resolved, findings := absent.ResolveLock()
	require.Empty(t, findings)
	require.Len(t, resolved.Entries, 1)
	assert.Equal(t, evidenceHashA, resolved.Entries[0].ContentSHA256)

	empty := skill.NewEvidenceIndex(harness.DefaultManifest(), skill.LockState{}, nil)
	assert.Empty(t, empty.DeclarationFindings())

	invalid := skill.NewEvidenceIndex(manifest, skill.LockState{
		Present: true,
		Valid:   false,
		Lock: skill.Lock{SchemaVersion: skill.LockSchemaVersion, Entries: []skill.LockEntry{
			evidenceLocalLock(entry, evidenceHashA),
		}},
	}, []skill.EntryScan{scan})
	invalidInspection := invalid.InspectEntry(entry)
	assert.Equal(t, skill.EntryInvalid, invalidInspection.Condition)
	assert.False(t, invalidInspection.HasLockEntry)
	assert.Empty(t, invalidInspection.Findings)
	assert.Empty(t, invalid.IntegrityFindings())
	assert.Empty(t, invalid.DeclarationFindings())
	invalidLock, invalidFindings := invalid.ResolveLock()
	assert.Equal(t, skill.Lock{}, invalidLock)
	require.Len(t, invalidFindings, 1)
	assert.Equal(t, evidenceInvalidLockCode, invalidFindings[0].Code)
}

func evidenceLocalEntry(id string) harness.SkillEntry {
	return harness.SkillEntry{
		ID:      harness.PortableID(id),
		Scope:   evidenceScope,
		Enabled: true,
		Source:  harness.SkillSource{Kind: harness.SkillSourceLocal, Path: harness.RelativePath(id)},
	}
}

func evidenceLocalLock(entry harness.SkillEntry, declaration string) skill.LockEntry {
	return skill.LockEntry{
		Scope:             entry.Scope,
		ID:                entry.ID,
		DeclarationSHA256: declaration,
		Source:            skill.Source{Type: harness.SkillSourceLocal, Path: entry.Source.Path},
		Destination:       skill.Destination(entry),
		ContentSHA256:     evidenceHashB,
	}
}

func evidenceCodes(findings []diagnostic.Diagnostic) []string {
	codes := make([]string, 0, len(findings))
	for _, finding := range findings {
		codes = append(codes, finding.Code)
	}
	return codes
}
