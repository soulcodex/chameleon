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
	serverFieldLevel    = 4
	arrayElementLevel   = 5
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

func renderConfigDocument(stageRoot string, settings parsedSettings, servers []nativeServer) []byte {
	writer := configJSON{}
	instructionsPath := filepath.ToSlash(filepath.Join(
		stageRoot, chameleonFolderName, harnessFolderName, harness.AgentsFileName,
	))
	writer.line(documentLevel, "{")
	if settings.HasSchema {
		writer.line(objectFieldLevel, jsonString(fieldSchema)+": "+jsonString(settings.Schema)+",")
	}
	writer.line(objectFieldLevel, jsonString(fieldInstructions)+": [")
	writer.line(collectionLevel, jsonString(instructionsPath))
	writer.line(objectFieldLevel, "],")
	writer.line(objectFieldLevel, jsonString(fieldMCP)+": {")
	if len(servers) == 0 {
		writer.line(collectionLevel, jsonString(fieldServers)+": {}")
	} else {
		writer.line(collectionLevel, jsonString(fieldServers)+": {")
		for index, server := range servers {
			writeNativeServer(&writer, server, index == len(servers)-1)
		}
		writer.line(collectionLevel, "}")
	}
	writer.line(objectFieldLevel, "}")
	writer.line(documentLevel, "}")
	return []byte(writer.builder.String())
}

func writeNativeServer(writer *configJSON, server nativeServer, last bool) {
	writer.line(serverLevel, jsonString(string(server.ID))+": {")
	if server.Type == transportLocal {
		writeLocalServer(writer, server)
	} else {
		writeRemoteServer(writer, server)
	}
	closeSuffix := ","
	if last {
		closeSuffix = ""
	}
	writer.line(serverLevel, "}"+closeSuffix)
}

func writeLocalServer(writer *configJSON, server nativeServer) {
	writer.line(serverFieldLevel, jsonString(fieldType)+": "+jsonString(transportLocal)+",")
	writer.line(serverFieldLevel, jsonString(fieldCommand)+": [")
	for index, part := range server.Command {
		suffix := ","
		if index == len(server.Command)-1 {
			suffix = ""
		}
		writer.line(arrayElementLevel, jsonString(part)+suffix)
	}
	writer.line(serverFieldLevel, "],")
	if server.HasCwd {
		writer.line(serverFieldLevel, jsonString(fieldCwd)+": "+jsonString(server.Cwd)+",")
	}
	if len(server.Environment) > 0 {
		writeStringMap(writer, serverFieldLevel, fieldEnvironment, server.Environment)
	}
	writer.line(serverFieldLevel, jsonString(fieldDisabled)+": "+strconv.FormatBool(server.Disabled))
}

func writeRemoteServer(writer *configJSON, server nativeServer) {
	writer.line(serverFieldLevel, jsonString(fieldType)+": "+jsonString(transportRemote)+",")
	writer.line(serverFieldLevel, jsonString(fieldURL)+": "+jsonString(server.URL)+",")
	if len(server.Headers) > 0 {
		writeStringMap(writer, serverFieldLevel, fieldHeaders, server.Headers)
	}
	if server.OAuthFalse {
		writer.line(serverFieldLevel, jsonString(fieldOAuth)+": false,")
	}
	writer.line(serverFieldLevel, jsonString(fieldDisabled)+": "+strconv.FormatBool(server.Disabled))
}

func writeStringMap(writer *configJSON, level int, field string, values map[string]nativeScalar) {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	writer.line(level, jsonString(field)+": {")
	for index, key := range keys {
		suffix := ","
		if index == len(keys)-1 {
			suffix = ""
		}
		writer.line(level+1, jsonString(key)+": "+nativeScalarJSON(values[key])+suffix)
	}
	writer.line(level, "},")
}
