package manifest

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"

	jsonadapter "github.com/soulcodex/chameleon/internal/adapters/json"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	codeLockDuplicate   = "lock.duplicate_key"
	codeLockInvalidJSON = "lock.invalid_json"
	codeLockSchema      = "lock.schema_invalid"

	messageLockDup    = "Skills lock contains a duplicate JSON object key."
	messageLockJSON   = "Skills lock is not valid JSON."
	messageLockSchema = "Skills lock violates the embedded JSON Schema constraint %s."

	fixLockDuplicate = "Keep one key for each lock object field."
	fixLockJSON      = "Store chameleon.skills.lock.json as one strict UTF-8 JSON document."
	fixLockSchema    = "Update chameleon.skills.lock.json to satisfy schemas/skills-lock.schema.json."

	lockTypeLocal = "local"
	lockTypeGit   = "git"

	messageLockEncode = "encode generated skills lock"
)

var errLockValidator = errors.New("skills lock codec requires a schema validator")

type lockJSON struct {
	SchemaVersion int             `json:"schema_version"`
	Entries       []lockEntryJSON `json:"entries"`
}

type lockEntryJSON struct {
	Scope             string         `json:"scope"`
	ID                string         `json:"id"`
	DeclarationSHA256 string         `json:"declaration_sha256"`
	Source            lockSourceJSON `json:"source"`
	Destination       string         `json:"destination"`
	ContentSHA256     string         `json:"content_sha256"`
}

type lockSourceJSON struct {
	Type           string `json:"type"`
	Path           string `json:"path,omitempty"`
	Repository     string `json:"repository,omitempty"`
	SkillPath      string `json:"skill_path,omitempty"`
	RequestedRef   string `json:"requested_ref,omitempty"`
	ResolvedCommit string `json:"resolved_commit,omitempty"`
}

// LockCodec serializes and validates the generated version1 skills lock.
type LockCodec struct {
	validator *schema.Validator
}

// NewLockCodec constructs a lock codec bound to the embedded schema validator.
func NewLockCodec(validator *schema.Validator) *LockCodec {
	return &LockCodec{validator: validator}
}

// Encode renders canonical version1 lock bytes for a resolved lock model.
func (c *LockCodec) Encode(lock skilldomain.Lock) ([]byte, error) {
	return EncodeLock(c.validator, lock)
}

// EncodeLock renders validated canonical version1 lock bytes with one final newline.
func EncodeLock(validator *schema.Validator, lock skilldomain.Lock) ([]byte, error) {
	if validator == nil {
		return nil, errLockValidator
	}
	if lock.SchemaVersion != skilldomain.LockSchemaVersion {
		return nil, errors.New(messageLockEncode)
	}
	if findings := skilldomain.ValidateLock(lock, harness.LockFileName); len(findings) > 0 {
		return nil, errors.New(messageLockEncode)
	}
	encoded, err := jsonv2.Marshal(toLockJSON(lock),
		jsontext.AllowInvalidUTF8(true),
		jsontext.EscapeForHTML(true),
		jsontext.EscapeForJS(true),
	)
	if err != nil {
		return nil, errors.New(messageLockEncode)
	}
	encoded = append(encoded, '\n')
	value, decodeErr := jsonadapter.Decode(encoded)
	if decodeErr != nil {
		return nil, errors.New(messageLockEncode)
	}
	issues, validateErr := validator.ValidateLock(value)
	if validateErr != nil || len(issues) > 0 {
		return nil, errors.New(messageLockEncode)
	}
	return encoded, nil
}

// DecodeLock parses strict JSON, validates its schema and decodes the lock model.
func DecodeLock(validator *schema.Validator, data []byte, path string) (skilldomain.Lock, bool, []diagnostic.Diagnostic, error) {
	if validator == nil {
		return skilldomain.Lock{}, false, nil, errLockValidator
	}
	value, decodeErr := jsonadapter.Decode(data)
	if errors.Is(decodeErr, jsonadapter.ErrDuplicateKey) {
		return skilldomain.Lock{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeLockDuplicate, path, diagnostic.Position{}, messageLockDup, fixLockDuplicate,
		)}, nil
	}
	if decodeErr != nil {
		return skilldomain.Lock{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeLockInvalidJSON, path, diagnostic.Position{}, messageLockJSON, fixLockJSON,
		)}, nil
	}
	issues, err := validator.ValidateLock(value)
	if err != nil {
		return skilldomain.Lock{}, false, nil, err
	}
	if len(issues) > 0 {
		findings := make([]diagnostic.Diagnostic, 0, len(issues))
		for _, issue := range issues {
			findings = append(findings, diagnostic.NewError(
				codeLockSchema, path, diagnostic.Position{},
				fmt.Sprintf(messageLockSchema, issue.Keyword), fixLockSchema,
			))
		}
		return skilldomain.Lock{}, false, findings, nil
	}
	lock, ok := decodeLockValue(value)
	if !ok {
		return skilldomain.Lock{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeLockSchema, path, diagnostic.Position{},
			fmt.Sprintf(messageLockSchema, "format"), fixLockSchema,
		)}, nil
	}
	findings := skilldomain.ValidateLock(lock, path)
	return lock, len(findings) == 0, findings, nil
}

func toLockJSON(lock skilldomain.Lock) lockJSON {
	entries := make([]lockEntryJSON, 0, len(lock.Entries))
	for _, entry := range lock.Entries {
		entries = append(entries, lockEntryJSON{
			Scope:             string(entry.Scope),
			ID:                string(entry.ID),
			DeclarationSHA256: entry.DeclarationSHA256,
			Source:            toLockSourceJSON(entry.Source),
			Destination:       string(entry.Destination),
			ContentSHA256:     entry.ContentSHA256,
		})
	}
	return lockJSON{SchemaVersion: lock.SchemaVersion, Entries: entries}
}

func toLockSourceJSON(source skilldomain.Source) lockSourceJSON {
	result := lockSourceJSON{Type: string(source.Type)}
	if source.Type == harness.SkillSourceLocal {
		result.Path = string(source.Path)
		return result
	}
	result.Repository = source.Repository
	result.SkillPath = string(source.SkillPath)
	result.RequestedRef = source.RequestedRef
	result.ResolvedCommit = source.ResolvedCommit
	return result
}

func decodeLockValue(value any) (skilldomain.Lock, bool) {
	root, ok := value.(map[string]any)
	if !ok {
		return skilldomain.Lock{}, false
	}
	rawEntries, ok := root["entries"].([]any)
	if !ok {
		return skilldomain.Lock{}, false
	}
	entries := make([]skilldomain.LockEntry, 0, len(rawEntries))
	for _, item := range rawEntries {
		entry, valid := decodeLockEntry(item)
		if !valid {
			return skilldomain.Lock{}, false
		}
		entries = append(entries, entry)
	}
	return skilldomain.Lock{SchemaVersion: skilldomain.LockSchemaVersion, Entries: entries}, true
}

func decodeLockEntry(item any) (skilldomain.LockEntry, bool) {
	raw, ok := item.(map[string]any)
	if !ok {
		return skilldomain.LockEntry{}, false
	}
	scope, scopeOK := stringField(raw, "scope")
	id, idOK := stringField(raw, "id")
	declaration, declOK := stringField(raw, "declaration_sha256")
	destination, destOK := stringField(raw, "destination")
	content, contentOK := stringField(raw, "content_sha256")
	source, sourceOK := decodeLockSource(raw["source"])
	if !scopeOK || !idOK || !declOK || !destOK || !contentOK || !sourceOK {
		return skilldomain.LockEntry{}, false
	}
	return skilldomain.LockEntry{
		Scope:             harness.PortableID(scope),
		ID:                harness.PortableID(id),
		DeclarationSHA256: declaration,
		Source:            source,
		Destination:       harness.RelativePath(destination),
		ContentSHA256:     content,
	}, true
}

func decodeLockSource(value any) (skilldomain.Source, bool) {
	raw, ok := value.(map[string]any)
	if !ok {
		return skilldomain.Source{}, false
	}
	kind, typeOK := stringField(raw, "type")
	if !typeOK {
		return skilldomain.Source{}, false
	}
	switch kind {
	case lockTypeLocal:
		path, pathOK := stringField(raw, keyPath)
		if !pathOK {
			return skilldomain.Source{}, false
		}
		return skilldomain.Source{
			Type: harness.SkillSourceLocal,
			Path: harness.RelativePath(path),
		}, true
	case lockTypeGit:
		repository, repoOK := stringField(raw, "repository")
		skillPath, pathOK := stringField(raw, "skill_path")
		resolved, resolvedOK := stringField(raw, "resolved_commit")
		if !repoOK || !pathOK || !resolvedOK {
			return skilldomain.Source{}, false
		}
		requested, _ := stringField(raw, "requested_ref")
		return skilldomain.Source{
			Type:           harness.SkillSourceGit,
			Repository:     repository,
			SkillPath:      harness.RepositoryPath(skillPath),
			RequestedRef:   requested,
			ResolvedCommit: resolved,
		}, true
	default:
		return skilldomain.Source{}, false
	}
}

func stringField(raw map[string]any, key string) (string, bool) {
	value, ok := raw[key]
	if !ok {
		return "", false
	}
	text, ok := value.(string)
	return text, ok
}
