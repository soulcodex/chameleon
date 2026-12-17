package manifest

import (
	"bytes"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// MembershipEditor edits one explicitly owned category membership through raw pinned YAML nodes and validates the result.
type MembershipEditor struct {
	validator *schema.Validator
}

const manifestName = string(harness.ManifestFileName)

// NewMembershipEditor constructs a membership editor bound to the embedded schema validator.
func NewMembershipEditor(validator *schema.Validator) *MembershipEditor {
	return &MembershipEditor{validator: validator}
}

// EditMembership appends or removes category membership entries without reserializing no-op edits.
func (e *MembershipEditor) EditMembership(data []byte, category source.Category, edit source.MembershipEdit) (source.MembershipResult, error) {
	meta, ok := membershipCategoryFor(category)
	if !ok {
		return source.MembershipResult{}, errMembershipCategory
	}
	if len(edit.Add) == 0 && len(edit.Remove) == 0 {
		return source.MembershipResult{}, nil
	}
	if e == nil || e.validator == nil {
		return source.MembershipResult{}, errMembershipValidator
	}
	document, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		return source.MembershipResult{Findings: parseFindings}, nil
	}
	root := rawRoot(document)
	if root == nil || root.Kind != yamlv4.MappingNode {
		return source.MembershipResult{}, errMembershipManifest
	}
	navigator := membershipNavigator{referenced: aliasTargets(document), category: meta}
	entries, refusal, err := navigator.entriesSequence(root, len(edit.Add) > 0)
	if err != nil {
		return source.MembershipResult{}, err
	}
	if refusal != nil {
		return source.MembershipResult{Findings: []diagnostic.Diagnostic{*refusal}}, nil
	}
	if len(edit.Remove) > 0 {
		entries.Content, refusal, err = removeEntries(entries.Content, edit.Remove, navigator)
		if err != nil {
			return source.MembershipResult{}, err
		}
		if refusal != nil {
			return source.MembershipResult{Findings: []diagnostic.Diagnostic{*refusal}}, nil
		}
	}
	for _, path := range edit.Add {
		entries.Content = append(entries.Content, freshEntry(path))
	}
	encoded, err := encodeDocument(document)
	if err != nil {
		return source.MembershipResult{}, err
	}
	findings, err := e.validateEncoded(encoded)
	if err != nil {
		return source.MembershipResult{}, err
	}
	return source.MembershipResult{Data: encoded, Changed: true, Findings: findings}, nil
}

func removeEntries(items []*yamlv4.Node, remove []harness.RelativePath, navigator membershipNavigator) ([]*yamlv4.Node, *diagnostic.Diagnostic, error) {
	removeSet := make(map[harness.RelativePath]bool, len(remove))
	for _, path := range remove {
		removeSet[path] = true
	}
	kept := make([]*yamlv4.Node, 0, len(items))
	removed := 0
	for _, item := range items {
		path, ok := rawEntryPath(item)
		if !ok || !removeSet[path] {
			kept = append(kept, item)
			continue
		}
		if refusal := navigator.removalRefusal(item); refusal != nil {
			return nil, refusal, nil
		}
		removed++
	}
	if removed != len(removeSet) {
		return nil, nil, errMembershipMissing
	}
	return kept, nil, nil
}

func encodeDocument(document *yamlv4.Node) ([]byte, error) {
	var buffer bytes.Buffer
	dumper, err := yamlv4.NewDumper(&buffer, yamlv4.WithV4Defaults())
	if err != nil {
		return nil, err
	}
	if err := dumper.Dump(document); err != nil {
		_ = dumper.Close()
		return nil, err
	}
	if err := dumper.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func (e *MembershipEditor) validateEncoded(data []byte) ([]diagnostic.Diagnostic, error) {
	node, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		return parseFindings, nil
	}
	return e.validateDocument(node)
}

func (e *MembershipEditor) validateDocument(document *yamlv4.Node) ([]diagnostic.Diagnostic, error) {
	projection, projectionFindings := yaml.ProjectJSON(document, manifestName)
	if len(projectionFindings) > 0 {
		return projectionFindings, nil
	}
	_, findings, err := Parse(projection, manifestName, e.validator)
	if err != nil {
		return nil, err
	}
	return findings, nil
}
