package formatter

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestJSONCellString(t *testing.T) {
	cell := NewJSONCell(map[string]any{
		"enabled": true,
		"name":    "web",
		"url":     "https://example.test?a=1&b=2",
	})
	require.Equal(t, `{
  "enabled": true,
  "name": "web",
  "url": "https://example.test?a=1&b=2"
}`, cell.String())
}

func TestJSONCellJSONFormatUsesRawValue(t *testing.T) {
	table := NewTable()
	table.AddRow([]Cell{
		NewStringCell("web"),
		NewJSONCell(map[string]any{
			"enabled": true,
			"name":    "web",
		}),
	})

	var buf bytes.Buffer
	err := NewFormatter(FormatJSON).Write(&buf, table)
	require.NoError(t, err)
	require.JSONEq(t, `[["web",{"enabled":true,"name":"web"}]]`, buf.String())
}
