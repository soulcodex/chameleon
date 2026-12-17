package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

func encodeJSON(value any) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func (r Renderer) writePayload(payload string) error {
	if _, err := io.WriteString(r.out, payload); err != nil {
		return fmt.Errorf(errWriteReport, err)
	}
	return nil
}
