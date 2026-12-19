package synchronize

import (
	"encoding/json/v2"
	"errors"
	"io/fs"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	stageReceiptSchemaVersion = 2
	sha256DigestHexLength     = 64
)

var errStageReceiptEncode = errors.New("encode stage ownership receipt")

type stageReceipt struct {
	SchemaVersion int                `json:"schema_version"`
	Profile       string             `json:"profile"`
	RootMode      fs.FileMode        `json:"root_mode"`
	ReceiptMode   fs.FileMode        `json:"receipt_mode"`
	Files         []receiptFile      `json:"files"`
	Directories   []receiptDirectory `json:"directories"`
}

type receiptFile struct {
	Path   string      `json:"path"`
	SHA256 string      `json:"sha256"`
	Mode   fs.FileMode `json:"mode"`
}

type receiptDirectory struct {
	Path string      `json:"path"`
	Mode fs.FileMode `json:"mode"`
}

func encodeStageReceipt(receipt stageReceipt) ([]byte, error) {
	normalized := normalizeReceipt(receipt)
	if findings := validateReceipt(normalized, stageReceiptFileName); len(findings) > 0 {
		return nil, errStageReceiptEncode
	}
	encoded, err := json.Marshal(normalized)
	if err != nil {
		return nil, errStageReceiptEncode
	}
	return append(encoded, '\n'), nil
}

func normalizeReceipt(receipt stageReceipt) stageReceipt {
	files := append([]receiptFile(nil), receipt.Files...)
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	directories := append([]receiptDirectory(nil), receipt.Directories...)
	sort.Slice(directories, func(i, j int) bool { return directories[i].Path < directories[j].Path })
	if files == nil {
		files = make([]receiptFile, 0)
	}
	if directories == nil {
		directories = make([]receiptDirectory, 0)
	}
	receipt.Files = files
	receipt.Directories = directories
	return receipt
}

func receiptSemanticsEqual(left, right stageReceipt) bool {
	left = normalizeReceipt(left)
	right = normalizeReceipt(right)
	if left.SchemaVersion != right.SchemaVersion || left.Profile != right.Profile ||
		left.RootMode != right.RootMode || left.ReceiptMode != right.ReceiptMode ||
		len(left.Files) != len(right.Files) || len(left.Directories) != len(right.Directories) {
		return false
	}
	for index := range left.Files {
		if left.Files[index] != right.Files[index] {
			return false
		}
	}
	for index := range left.Directories {
		if left.Directories[index] != right.Directories[index] {
			return false
		}
	}
	return true
}

func decodeStageReceipt(data []byte, path string) (stageReceipt, []diagnostic.Diagnostic, error) {
	var receipt stageReceipt
	err := json.Unmarshal(data, &receipt, json.RejectUnknownMembers(true))
	if err != nil {
		return stageReceipt{}, invalidReceiptFinding(path), nil
	}
	findings := validateReceipt(receipt, path)
	if len(findings) > 0 {
		return stageReceipt{}, findings, nil
	}
	return normalizeReceipt(receipt), nil, nil
}

func invalidReceiptFinding(path string) []diagnostic.Diagnostic {
	return []diagnostic.Diagnostic{diagnostic.NewError(
		codeStageReceipt, path, diagnostic.Position{}, messageStageReceipt, fixStageReceipt,
	)}
}

func validateReceipt(receipt stageReceipt, path string) []diagnostic.Diagnostic {
	if receipt.SchemaVersion != stageReceiptSchemaVersion || len(receipt.Files) == 0 {
		return invalidReceiptFinding(path)
	}
	if receipt.Profile != "" {
		if _, err := harness.ParsePortableID(receipt.Profile); err != nil {
			return invalidReceiptFinding(path)
		}
	}
	if receipt.RootMode != change.DirectoryModePrivate || receipt.ReceiptMode != change.FileModeRegular {
		return invalidReceiptFinding(path)
	}
	files := make(map[string]string, len(receipt.Files))
	directories := make(map[string]string, len(receipt.Directories))
	lowerFiles := make(map[string]string, len(receipt.Files))
	lowerDirectories := make(map[string]string, len(receipt.Directories))
	for _, file := range receipt.Files {
		if !validStagePath(file.Path) || !validLowerHexDigest(file.SHA256) || !validReceiptFileMode(file.Mode) {
			return invalidReceiptFinding(path)
		}
		key := strings.ToLower(file.Path)
		if _, exists := lowerFiles[key]; exists {
			return invalidReceiptFinding(path)
		}
		files[file.Path] = file.SHA256
		lowerFiles[key] = file.Path
	}
	for _, directory := range receipt.Directories {
		if !validStagePath(directory.Path) || directory.Mode != change.DirectoryModePrivate {
			return invalidReceiptFinding(path)
		}
		key := strings.ToLower(directory.Path)
		if _, exists := lowerDirectories[key]; exists {
			return invalidReceiptFinding(path)
		}
		directories[directory.Path] = directory.Path
		lowerDirectories[key] = directory.Path
	}
	for lower, file := range lowerFiles {
		if _, exists := lowerDirectories[lower]; exists {
			return invalidReceiptFinding(path)
		}
		if receiptPathAncestorCollision(file, lowerFiles, lowerDirectories) {
			return invalidReceiptFinding(path)
		}
	}
	for directory := range directories {
		if !parentsListed(directory, lowerDirectories) {
			return invalidReceiptFinding(path)
		}
	}
	for filePath := range files {
		if !parentsListed(filePath, lowerDirectories) && strings.Contains(filePath, "/") {
			return invalidReceiptFinding(path)
		}
	}
	return nil
}

func validReceiptFileMode(mode fs.FileMode) bool {
	return mode == change.FileModeRegular || mode == change.FileModeExecutable
}

func receiptPathAncestorCollision(
	filePath string,
	lowerFiles map[string]string,
	lowerDirectories map[string]string,
) bool {
	segments := strings.Split(strings.ToLower(filePath), "/")
	for index := 1; index < len(segments); index++ {
		ancestor := strings.Join(segments[:index], "/")
		if _, exists := lowerFiles[ancestor]; exists {
			return true
		}
	}
	for lower := range lowerFiles {
		if lower == strings.ToLower(filePath) {
			continue
		}
		if strings.HasPrefix(lower, strings.ToLower(filePath)+"/") {
			return true
		}
	}
	for lower := range lowerDirectories {
		if strings.HasPrefix(lower, strings.ToLower(filePath)+"/") {
			return true
		}
	}
	return false
}

func parentsListed(path string, lowerDirectories map[string]string) bool {
	if !strings.Contains(path, "/") {
		return true
	}
	parts := strings.Split(strings.ToLower(path), "/")
	for index := 1; index < len(parts); index++ {
		if _, exists := lowerDirectories[strings.Join(parts[:index], "/")]; !exists {
			return false
		}
	}
	return true
}

func validStagePath(path string) bool {
	if path == "" || path == stageReceiptFileName || strings.HasPrefix(path, stageReceiptFileName+"/") {
		return false
	}
	return skilldomain.ValidResourcePath(path)
}

func validLowerHexDigest(value string) bool {
	if len(value) != sha256DigestHexLength {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if character >= '0' && character <= '9' || character >= 'a' && character <= 'f' {
			continue
		}
		return false
	}
	return true
}
