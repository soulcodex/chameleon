package skill_test

import (
	"context"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/change"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	testCodeEntryMissing        = "lock.entry_missing"
	testCodeMarkdownOverLimit   = "markdown.over_line_limit"
	testCodeSelectionAmbiguous  = "skill.install_selection_ambiguous"
	testOverLimitLine           = "line\n"
	testScopeSharedYAML         = "scope: shared"
	testAlphaDataPath           = "alpha/data.txt"
	testAlphaHeading            = "# alpha"
	testBetaHeading             = "# beta"
	testLocalHeading            = "# Local"
	testCLIScopeFlag            = "--scope"
	testCLIFormatFlag           = "--format"
	testCLICommittedPrefix      = "Committed ("
	testSelectionPromptHeader   = "Multiple skills were found:"
	testReportInstall           = "install report=%#v"
	testReportInitialInstall    = "initial install report=%#v"
	testReportLocalDeclare      = "local declare report=%#v"
	testReportCheckErrors       = "check errors=%#v"
	testImportSharedNotePath    = "shared-note.txt"
	testImportScriptPath        = "bin/run.sh"
	testImportBinaryPath        = ".secret/raw.bin"
	testImportLinkPath          = "docs/shared-link.txt"
	testCodePayloadLimit        = "skill.payload_limit"
	testCodeResourceSpecial     = "skill.resource_special"
	testCodeMetadataDescription = "skill.metadata_description"
	testAlphaDescription        = "Alpha fixture"
	testBetaDescription         = "Beta fixture"
	testCLIOutputFormat         = "stdout=%q stderr=%q"
)

func (f *fixture) checkUpdates(request skillapp.CheckUpdatesRequest) (skillapp.UpdateReport, error) {
	request.Selection = f.selection()
	return f.service.CheckUpdates(context.Background(), request)
}

func (f *fixture) update(request skillapp.UpdateRequest) (skillapp.UpdateReport, error) {
	request.Selection = f.selection()
	return f.service.Update(context.Background(), request)
}

func (f *fixture) importDirectory(request skillapp.ImportRequest) (change.Report, error) {
	request.Selection = f.selection()
	return f.service.Import(context.Background(), request)
}

func (f *fixture) removeSkill(request skillapp.RemoveRequest) (change.Report, error) {
	request.Selection = f.selection()
	return f.service.Remove(context.Background(), request)
}

func (f *fixture) recoverMetadata(request skillapp.RecoverRequest) (change.Report, error) {
	request.Selection = f.selection()
	return f.service.RecoverMetadata(context.Background(), request)
}

func updateItemFor(t *testing.T, report skillapp.UpdateReport, scope, id string) skillapp.UpdateItem {
	t.Helper()
	for _, item := range report.Items {
		if item.Scope == scope && item.ID == id {
			return item
		}
	}
	t.Fatalf("update item %s/%s not found in %#v", scope, id, report.Items)
	return skillapp.UpdateItem{}
}
