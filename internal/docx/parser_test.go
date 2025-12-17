package docx

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/edamplified/go2markdown/internal/types"
)

// TestParser_Parse tests basic parsing functionality.
// This is a placeholder test - actual test files would be needed for full testing.
func TestParser_Parse(t *testing.T) {
	parser := NewParser()
	if parser == nil {
		t.Fatal("NewParser() returned nil")
	}
}

// TestParser_DetectHeading tests heading detection logic.
func TestParser_DetectHeading(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name     string
		styleID  string
		expected int
	}{
		{"Heading 1", "Heading 1", 1},
		{"Heading 2", "Heading 2", 2},
		{"heading1", "heading1", 1},
		{"heading 3", "heading 3", 3},
		{"Not a heading", "Normal", 0},
		{"Empty", "", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// This is a simplified test - full implementation would require
			// creating mock paragraph structures
			_ = parser
			_ = tt
			// TODO: Implement full test with mock structures
		})
	}
}

// TestDocumentData_Empty tests that DocumentData can be created empty.
func TestDocumentData_Empty(t *testing.T) {
	data := &types.DocumentData{}
	// In Go, slices are nil by default, which is valid
	// We can append to nil slices, so this is fine
	_ = data.Headings
	_ = data.Paragraphs
	_ = data.Tables
	_ = data.Images
	_ = data.Lists
	_ = data.Links
}

// TestParser_WithRealFile is a convenience test that can be used with any DOCX file.
// Set the DOCX_FILE environment variable to the path of your DOCX file.
// Example: DOCX_FILE=./testdata/docx/simple.docx go test -run TestParser_WithRealFile ./internal/docx/...
func TestParser_WithRealFile(t *testing.T) {
	docxFile := os.Getenv("DOCX_FILE")
	if docxFile == "" {
		t.Skip("Set DOCX_FILE environment variable to test with a real file")
	}

	parser := NewParser()
	data, err := parser.Parse(docxFile)
	if err != nil {
		t.Fatalf("Failed to parse %s: %v", docxFile, err)
	}

	if data == nil {
		t.Fatal("Parser returned nil data")
	}

	t.Logf("Successfully parsed %s:", docxFile)
	t.Logf("  Headings: %d", len(data.Headings))
	t.Logf("  Paragraphs: %d", len(data.Paragraphs))
	t.Logf("  Tables: %d", len(data.Tables))
	t.Logf("  Images: %d", len(data.Images))
	t.Logf("  Lists: %d", len(data.Lists))
	t.Logf("  Links: %d", len(data.Links))

	// Print actual content
	t.Logf("\n=== HEADINGS ===")
	for i, h := range data.Headings {
		t.Logf("[H%d] %s", h.Level, h.Text)
		if i >= 20 { // Limit output
			t.Logf("... and %d more headings", len(data.Headings)-i-1)
			break
		}
	}

	t.Logf("\n=== PARAGRAPHS ===")
	for i, p := range data.Paragraphs {
		text := p.Text
		if len(text) > 200 {
			text = text[:200] + "..."
		}
		formatting := ""
		if p.Formatting.Bold {
			formatting += "bold "
		}
		if p.Formatting.Italic {
			formatting += "italic "
		}
		if p.Formatting.Underline {
			formatting += "underline "
		}
		if p.Formatting.Code {
			formatting += "code "
		}
		if formatting != "" {
			formatting = " [" + strings.TrimSpace(formatting) + "]"
		}
		t.Logf("%d. %s%s", i+1, text, formatting)
		if i >= 20 { // Limit output
			t.Logf("... and %d more paragraphs", len(data.Paragraphs)-i-1)
			break
		}
	}

	t.Logf("\n=== TABLES ===")
	for i, table := range data.Tables {
		t.Logf("Table %d (%d rows):", i+1, len(table.Rows))
		for j, row := range table.Rows {
			if j >= 5 { // Show first 5 rows
				t.Logf("  ... and %d more rows", len(table.Rows)-j)
				break
			}
			cellTexts := make([]string, len(row))
			for k, cell := range row {
				text := cell.Content
				if len(text) > 30 {
					text = text[:30] + "..."
				}
				if text == "" {
					text = "(empty)"
				}
				span := ""
				if cell.ColSpan > 1 || cell.RowSpan > 1 {
					span = fmt.Sprintf(" [colspan=%d,rowspan=%d]", cell.ColSpan, cell.RowSpan)
				}
				cellTexts[k] = text + span
			}
			t.Logf("  Row %d: %s", j+1, strings.Join(cellTexts, " | "))
		}
	}

	t.Logf("\n=== LISTS ===")
	for i, list := range data.Lists {
		listType := "unordered"
		if list.Ordered {
			listType = "ordered"
		}
		t.Logf("List %d (%s, %d items):", i+1, listType, len(list.Items))
		for j, item := range list.Items {
			if j >= 10 { // Show first 10 items
				t.Logf("  ... and %d more items", len(list.Items)-j)
				break
			}
			indent := strings.Repeat("  ", item.Level)
			text := item.Text
			if len(text) > 100 {
				text = text[:100] + "..."
			}
			t.Logf("%s- %s", indent, text)
		}
	}

	t.Logf("\n=== LINKS ===")
	for i, link := range data.Links {
		t.Logf("%d. %s -> %s", i+1, link.Text, link.URL)
		if i >= 10 { // Show first 10 links
			t.Logf("... and %d more links", len(data.Links)-i-1)
			break
		}
	}

	t.Logf("\n=== IMAGES ===")
	for i, img := range data.Images {
		t.Logf("%d. %s (%s, %d bytes)", i+1, img.Filename, img.Format, len(img.Data))
	}
}
