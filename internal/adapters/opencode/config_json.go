package opencode

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/tailscale/hujson"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	jsonIndentWidth     = 2
	harnessFolderName   = "harness"
	chameleonFolderName = "chameleon"
	documentLevel       = 0
	objectFieldLevel    = 1
	collectionLevel     = 2
	serverLevel         = 3
	nativeFilePrefix    = "{file:"
	nativeEnvEscape     = `\u007benv:`
	nativeFileEscape    = `\u007bfile:`
)

type configJSON struct {
	builder strings.Builder
}

func (w *configJSON) line(level int, text string) {
	if level > 0 {
		w.builder.WriteString(strings.Repeat(" ", level*jsonIndentWidth))
	}
	w.builder.WriteString(text)
	w.builder.WriteByte('\n')
}

func jsonString(value string) string {
	quoted := string(hujson.String(value))
	quoted = strings.ReplaceAll(quoted, jsoncEscapePlaceholder, nativeEnvEscape)
	return strings.ReplaceAll(quoted, nativeFilePrefix, nativeFileEscape)
}

func nativeScalarJSON(value nativeScalar) string {
	if !value.isRef {
		return jsonString(value.text)
	}
	prefix := jsonString(value.text)
	marker := string(hujson.String(jsoncEscapePlaceholder + value.env + jsoncEscapeSuffix))
	return prefix[:len(prefix)-1] + marker[1:]
}

func configInstructionValue(outputRoot string) string {
	return filepath.ToSlash(filepath.Join(
		outputRoot, chameleonFolderName, harnessFolderName, harness.AgentsFileName,
	))
}

func renderConfigDocument(outputRoot string, settings parsedSettings, servers []nativeServer) []byte {
	writer := configJSON{}
	instructionPath := configInstructionValue(outputRoot)
	writer.line(documentLevel, "{")
	if settings.HasSchema {
		writer.line(objectFieldLevel, jsonString(fieldSchema)+": "+jsonString(settings.Schema)+",")
	}
	writer.line(objectFieldLevel, jsonString(fieldInstructions)+": [")
	writer.line(collectionLevel, jsonString(instructionPath))
	writer.line(objectFieldLevel, "],")
	writer.line(objectFieldLevel, jsonString(fieldMCP)+": {")
	if len(servers) == 0 {
		writer.line(collectionLevel, jsonString(fieldServers)+": {}")
	} else {
		writer.line(collectionLevel, jsonString(fieldServers)+": {")
		for index, server := range servers {
			suffix := ","
			if index == len(servers)-1 {
				suffix = ""
			}
			writer.line(serverLevel, jsonString(string(server.ID))+": "+string(renderServerValue(server))+suffix)
		}
		writer.line(collectionLevel, "}")
	}
	writer.line(objectFieldLevel, "}")
	writer.line(documentLevel, "}")
	return []byte(writer.builder.String())
}

func renderServerValue(server nativeServer) []byte {
	var builder strings.Builder
	builder.WriteString("{")
	writeField := func(index int, name, value string) {
		if index > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(jsonString(name))
		builder.WriteByte(':')
		builder.WriteString(value)
	}
	if server.Type == transportLocal {
		writeField(0, fieldType, jsonString(transportLocal))
		command := make([]string, 0, len(server.Command))
		for _, part := range server.Command {
			command = append(command, jsonString(part))
		}
		writeField(1, fieldCommand, "["+strings.Join(command, ",")+"]")
		fields := 2
		if server.HasCwd {
			writeField(fields, fieldCwd, jsonString(server.Cwd))
			fields++
		}
		if len(server.Environment) > 0 {
			writeField(fields, fieldEnvironment, renderStringMapValue(server.Environment))
			fields++
		}
		writeField(fields, fieldDisabled, strconv.FormatBool(server.Disabled))
	} else {
		writeField(0, fieldType, jsonString(transportRemote))
		writeField(1, fieldURL, jsonString(server.URL))
		fields := 2
		if len(server.Headers) > 0 {
			writeField(fields, fieldHeaders, renderStringMapValue(server.Headers))
			fields++
		}
		if server.OAuthFalse {
			writeField(fields, fieldOAuth, "false")
			fields++
		}
		writeField(fields, fieldDisabled, strconv.FormatBool(server.Disabled))
	}
	builder.WriteString("}")
	return []byte(builder.String())
}

func renderStringMapValue(values map[string]nativeScalar) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var builder strings.Builder
	builder.WriteByte('{')
	for index, key := range keys {
		if index > 0 {
			builder.WriteByte(',')
		}
		builder.WriteString(jsonString(key))
		builder.WriteByte(':')
		builder.WriteString(nativeScalarJSON(values[key]))
	}
	builder.WriteByte('}')
	return builder.String()
}
