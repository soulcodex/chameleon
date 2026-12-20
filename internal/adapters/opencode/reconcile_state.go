package opencode

import (
	"errors"
	"github.com/soulcodex/chameleon/internal/application/source"
	"io/fs"
	"unicode/utf8"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/tailscale/hujson"
)

type configFile struct {
	filename string
	raw      []byte
	mode     fs.FileMode
	doc      hujson.Value
	root     *hujson.Object
}

func targetError(code, relative, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, logicalPath(relative), diagnostic.Position{}, message, fix)
}

func targetWarning(code, relative, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewWarning(code, logicalPath(relative), diagnostic.Position{}, message, fix)
}

func loadExistingConfig(reader source.RootReader) (*configFile, []diagnostic.Diagnostic, error) {
	if reader == nil {
		return nil, nil, nil
	}
	candidates := []string{configJSONName, configJSONCName}
	caseFindings, err := checkCaseCollisions(reader, candidates)
	if err != nil {
		return nil, nil, err
	}
	if len(caseFindings) > 0 {
		return nil, caseFindings, nil
	}
	present := make([]string, 0, len(candidates))
	modes := make(map[string]fs.FileMode, len(candidates))
	for _, filename := range candidates {
		info, err := reader.Lstat(filename)
		if err != nil {
			if errors.Is(err, source.ErrPathEscape) {
				return nil, []diagnostic.Diagnostic{targetError(
					codePathConflict, filename, messagePathConflict, fixPathConflict,
				)}, nil
			}
			return nil, nil, err
		}
		if !info.Exists {
			continue
		}
		if info.IsSymlink || !info.IsRegular {
			return nil, []diagnostic.Diagnostic{targetError(
				codePathConflict, filename, messagePathConflict, fixPathConflict,
			)}, nil
		}
		present = append(present, filename)
		modes[filename] = info.Mode
	}
	if len(present) == len(candidates) {
		return nil, []diagnostic.Diagnostic{targetError(
			codeConfigAmbiguous, "", messageConfigAmbiguous, fixConfigAmbiguous,
		)}, nil
	}
	if len(present) == 0 {
		return nil, nil, nil
	}
	filename := present[0]
	data, err := reader.ReadFile(filename)
	if err != nil {
		if errors.Is(err, source.ErrPathEscape) || errors.Is(err, source.ErrNotRegular) {
			return nil, []diagnostic.Diagnostic{targetError(
				codePathConflict, filename, messagePathConflict, fixPathConflict,
			)}, nil
		}
		return nil, nil, err
	}
	config, findings, err := parseConfigFile(filename, data)
	if err != nil {
		return nil, nil, err
	}
	if len(findings) > 0 {
		return nil, findings, nil
	}
	config.mode = modes[filename]
	return config, nil, nil
}

func parseConfigFile(filename string, raw []byte) (*configFile, []diagnostic.Diagnostic, error) {
	if !utf8.Valid(raw) {
		return nil, []diagnostic.Diagnostic{configInvalid(filename)}, nil
	}
	doc, err := hujson.Parse(raw)
	if err != nil {
		return nil, []diagnostic.Diagnostic{configInvalid(filename)}, nil
	}
	root, ok := doc.Value.(*hujson.Object)
	if !ok {
		return nil, []diagnostic.Diagnostic{configInvalid(filename)}, nil
	}
	if _, ok := objectMemberMap(root); !ok {
		return nil, []diagnostic.Diagnostic{configUnsupported(filename)}, nil
	}
	return &configFile{filename: filename, raw: raw, doc: doc, root: root}, nil, nil
}

func configInvalid(filename string) diagnostic.Diagnostic {
	return targetError(codeConfigInvalid, filename, messageConfigInvalid, fixConfigRepair)
}

func configUnsupported(relative string) diagnostic.Diagnostic {
	return targetError(codeConfigUnsupported, relative, messageConfigUnsupported, fixConfigRepair)
}

func configKey(filename, key string) string {
	return filename + "#" + key
}

type objectEntry struct {
	name  string
	index int
	value hujson.Value
}

func objectMemberMap(object *hujson.Object) (map[string]objectEntry, bool) {
	entries := make(map[string]objectEntry, len(object.Members))
	for index, member := range object.Members {
		name, ok := literalString(member.Name.Value)
		if !ok {
			return nil, false
		}
		if _, exists := entries[name]; exists {
			return nil, false
		}
		entries[name] = objectEntry{name: name, index: index, value: member.Value}
	}
	return entries, true
}

func (c *configFile) member(name string) (objectEntry, bool) {
	entries, ok := objectMemberMap(c.root)
	if !ok {
		return objectEntry{}, false
	}
	entry, found := entries[name]
	return entry, found
}
