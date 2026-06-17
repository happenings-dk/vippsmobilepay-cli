// Package output renders Vipps MobilePay API responses as JSON for humans and agents.
package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
)

// Render writes raw JSON to w. When compact is true it emits a single line
// (newline-delimited friendly); otherwise it pretty-prints with 2-space indent.
// Invalid/empty JSON is written through verbatim so nothing is ever swallowed.
func Render(w io.Writer, raw json.RawMessage, compact bool) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return nil
	}

	var buf bytes.Buffer
	if compact {
		if err := json.Compact(&buf, trimmed); err != nil {
			return writeLine(w, trimmed)
		}
	} else {
		if err := json.Indent(&buf, trimmed, "", "  "); err != nil {
			return writeLine(w, trimmed)
		}
	}
	return writeLine(w, buf.Bytes())
}

func writeLine(w io.Writer, b []byte) error {
	if _, err := w.Write(b); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	_, err := io.WriteString(w, "\n")
	return err
}
