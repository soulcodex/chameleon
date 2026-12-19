package filesystem

import (
	stdjson "encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"strconv"

	jsonadapter "github.com/soulcodex/chameleon/internal/adapters/json"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	codeOwnershipNotRegular   = "ownership.not_regular"
	codeOwnershipInvalidJSON  = "ownership.invalid_json"
	codeOwnershipDuplicateKey = "ownership.duplicate_key"
	codeOwnershipSchema       = "ownership.schema_invalid"

	messageOwnershipNotRegular  = "Skills ownership receipt must be a regular file."
	messageOwnershipInvalidJSON = "Skills ownership receipt is not valid JSON."
	messageOwnershipDuplicate   = "Skills ownership receipt contains a duplicate JSON object key."
	messageOwnershipSchema      = "Skills ownership receipt violates the embedded JSON Schema constraint %s."

	fixOwnershipNotRegular  = "Replace the ownership receipt path with a regular file or remove it explicitly."
	fixOwnershipInvalidJSON = "Store skills-owned.json as one strict UTF-8 JSON document."
	fixOwnershipDuplicate   = "Keep one key for each ownership receipt object field."
	fixOwnershipSchema      = "Update skills-owned.json to satisfy schemas/skills-owned.schema.json."
	messageOwnershipEncode  = "encode generated skills ownership receipt"
)

var errOwnershipValidator = errors.New("skills ownership codec requires a schema validator")

type ownershipJSON struct {
	SchemaVersion int                  `json:"schema_version"`
	Root          string               `json:"root"`
	Entries       []ownershipEntryJSON `json:"entries"`
}

type ownershipEntryJSON struct {
	Scope             string   `json:"scope"`
	ID                string   `json:"id"`
	Target            string   `json:"target"`
	DeclarationSHA256 string   `json:"declaration_sha256"`
	ContentSHA256     string   `json:"content_sha256"`
	Files             []string `json:"files"`
}

// EncodeOwnership renders validated canonical ownership receipt bytes.
func (m *Mutator) EncodeOwnership(receipt skilldomain.Ownership) ([]byte, error) {
	return encodeOwnership(m.validator, receipt)
}

func encodeOwnership(validator *schema.Validator, receipt skilldomain.Ownership) ([]byte, error) {
	if validator == nil {
		return nil, errOwnershipValidator
	}
	sorted := skilldomain.SortOwnership(receipt)
	if sorted.SchemaVersion != skilldomain.OwnershipSchemaVersion {
		return nil, errors.New(messageOwnershipEncode)
	}
	if findings := skilldomain.ValidateOwnership(sorted, skilldomain.OwnershipFileName); len(findings) > 0 {
		return nil, errors.New(messageOwnershipEncode)
	}
	encoded, err := jsonv2.Marshal(toOwnershipJSON(sorted),
		jsontext.AllowInvalidUTF8(true),
		jsontext.EscapeForHTML(true),
		jsontext.EscapeForJS(true),
	)
	if err != nil {
		return nil, errors.New(messageOwnershipEncode)
	}
	encoded = append(encoded, '\n')
	value, decodeErr := jsonadapter.Decode(encoded)
	if decodeErr != nil {
		return nil, errors.New(messageOwnershipEncode)
	}
	issues, validateErr := validator.ValidateOwnership(value)
	if validateErr != nil || len(issues) > 0 {
		return nil, errors.New(messageOwnershipEncode)
	}
	return encoded, nil
}

func toOwnershipJSON(receipt skilldomain.Ownership) ownershipJSON {
	entries := make([]ownershipEntryJSON, 0, len(receipt.Entries))
	for _, entry := range receipt.Entries {
		files := append([]string(nil), entry.Files...)
		if files == nil {
			files = make([]string, 0)
		}
		entries = append(entries, ownershipEntryJSON{
			Scope:             string(entry.Scope),
			ID:                string(entry.ID),
			Target:            string(entry.Target),
			DeclarationSHA256: entry.DeclarationSHA256,
			ContentSHA256:     entry.ContentSHA256,
			Files:             files,
		})
	}
	return ownershipJSON{SchemaVersion: receipt.SchemaVersion, Root: receipt.Root, Entries: entries}
}

func decodeOwnership(validator *schema.Validator, data []byte, path string) (skilldomain.Ownership, bool, []diagnostic.Diagnostic, error) {
	if validator == nil {
		return skilldomain.Ownership{}, false, nil, errOwnershipValidator
	}
	value, decodeErr := jsonadapter.Decode(data)
	if errors.Is(decodeErr, jsonadapter.ErrDuplicateKey) {
		return skilldomain.Ownership{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeOwnershipDuplicateKey, path, diagnostic.Position{}, messageOwnershipDuplicate, fixOwnershipDuplicate,
		)}, nil
	}
	if decodeErr != nil {
		return skilldomain.Ownership{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeOwnershipInvalidJSON, path, diagnostic.Position{}, messageOwnershipInvalidJSON, fixOwnershipInvalidJSON,
		)}, nil
	}
	issues, err := validator.ValidateOwnership(value)
	if err != nil {
		return skilldomain.Ownership{}, false, nil, err
	}
	if len(issues) > 0 {
		findings := make([]diagnostic.Diagnostic, 0, len(issues))
		for _, issue := range issues {
			findings = append(findings, diagnostic.NewError(
				codeOwnershipSchema, path, diagnostic.Position{},
				fmt.Sprintf(messageOwnershipSchema, issue.Keyword), fixOwnershipSchema,
			))
		}
		return skilldomain.Ownership{}, false, findings, nil
	}
	receipt, ok := decodeOwnershipValue(value)
	if !ok {
		return skilldomain.Ownership{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeOwnershipSchema, path, diagnostic.Position{},
			fmt.Sprintf(messageOwnershipSchema, "format"), fixOwnershipSchema,
		)}, nil
	}
	findings := skilldomain.ValidateOwnership(receipt, path)
	return receipt, len(findings) == 0, findings, nil
}

func decodeOwnershipValue(value any) (skilldomain.Ownership, bool) {
	root, ok := value.(map[string]any)
	if !ok {
		return skilldomain.Ownership{}, false
	}
	versionNumber, ok := root["schema_version"].(stdjson.Number)
	if !ok {
		return skilldomain.Ownership{}, false
	}
	version, err := strconv.Atoi(versionNumber.String())
	if err != nil {
		return skilldomain.Ownership{}, false
	}
	rootText, ok := root["root"].(string)
	if !ok {
		return skilldomain.Ownership{}, false
	}
	rawEntries, ok := root["entries"].([]any)
	if !ok {
		return skilldomain.Ownership{}, false
	}
	entries := make([]skilldomain.OwnershipEntry, 0, len(rawEntries))
	for _, item := range rawEntries {
		entry, valid := decodeOwnershipEntry(item)
		if !valid {
			return skilldomain.Ownership{}, false
		}
		entries = append(entries, entry)
	}
	return skilldomain.Ownership{SchemaVersion: version, Root: rootText, Entries: entries}, true
}

func decodeOwnershipEntry(item any) (skilldomain.OwnershipEntry, bool) {
	raw, ok := item.(map[string]any)
	if !ok {
		return skilldomain.OwnershipEntry{}, false
	}
	scope, scopeOK := ownershipStringField(raw, "scope")
	id, idOK := ownershipStringField(raw, "id")
	target, targetOK := ownershipStringField(raw, "target")
	declaration, declarationOK := ownershipStringField(raw, "declaration_sha256")
	content, contentOK := ownershipStringField(raw, "content_sha256")
	rawFiles, filesOK := raw["files"].([]any)
	if !scopeOK || !idOK || !targetOK || !declarationOK || !contentOK || !filesOK {
		return skilldomain.OwnershipEntry{}, false
	}
	files := make([]string, 0, len(rawFiles))
	for _, rawFile := range rawFiles {
		file, ok := rawFile.(string)
		if !ok {
			return skilldomain.OwnershipEntry{}, false
		}
		files = append(files, file)
	}
	return skilldomain.OwnershipEntry{
		Scope:             harness.PortableID(scope),
		ID:                harness.PortableID(id),
		Target:            harness.ResourcePath(target),
		DeclarationSHA256: declaration,
		ContentSHA256:     content,
		Files:             files,
	}, true
}

func ownershipStringField(raw map[string]any, key string) (string, bool) {
	value, ok := raw[key]
	if !ok {
		return "", false
	}
	text, ok := value.(string)
	return text, ok
}
