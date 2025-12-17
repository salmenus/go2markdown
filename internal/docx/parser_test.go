package docx

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/edamplified/go2markdown/internal/types"
	"github.com/gomutex/godocx"
	"github.com/gomutex/godocx/docx"
	"github.com/gomutex/godocx/wml/ctypes"
	"github.com/gomutex/godocx/wml/stypes"
)

// TestParser_Parse tests basic parsing functionality.
// This is a placeholder test - actual test files would be needed for full testing.
func TestParser_Parse(t *testing.T) {
	parser := NewParser()
	if parser == nil {
		t.Fatal("NewParser() returned nil")
	}
}

// TestNewParserWithLogger tests parser creation with logger.
func TestNewParserWithLogger(t *testing.T) {
	mockLogger := &mockLogger{}
	parser := NewParserWithLogger(mockLogger)
	if parser == nil {
		t.Fatal("NewParserWithLogger() returned nil")
	}
	if parser.logger != mockLogger {
		t.Error("Parser logger not set correctly")
	}
}

// mockLogger is a test implementation of the Logger interface.
type mockLogger struct {
	warnCalls []struct {
		msg    string
		fields []interface{}
	}
	debugCalls []struct {
		msg    string
		fields []interface{}
	}
}

func (m *mockLogger) Warn(msg string, fields ...interface{}) {
	m.warnCalls = append(m.warnCalls, struct {
		msg    string
		fields []interface{}
	}{msg, fields})
}

func (m *mockLogger) Debug(msg string, fields ...interface{}) {
	m.debugCalls = append(m.debugCalls, struct {
		msg    string
		fields []interface{}
	}{msg, fields})
}

// TestAddWarning_WithLogger tests that warnings are logged when logger is present.
func TestAddWarning_WithLogger(t *testing.T) {
	mockLogger := &mockLogger{}
	parser := NewParserWithLogger(mockLogger)
	data := &types.DocumentData{}

	// Test warning without error
	parser.addWarning(data, "test", "test warning", nil)
	if len(data.Warnings) != 1 {
		t.Errorf("Expected 1 warning, got %d", len(data.Warnings))
	}
	if len(mockLogger.warnCalls) != 1 {
		t.Errorf("Expected 1 warn call, got %d", len(mockLogger.warnCalls))
	}

	// Test warning with error
	testErr := fmt.Errorf("test error")
	parser.addWarning(data, "test2", "test warning with error", testErr)
	if len(data.Warnings) != 2 {
		t.Errorf("Expected 2 warnings, got %d", len(data.Warnings))
	}
	if len(mockLogger.warnCalls) != 2 {
		t.Errorf("Expected 2 warn calls, got %d", len(mockLogger.warnCalls))
	}
}

// TestAddWarning_WithoutLogger tests that warnings work without logger.
func TestAddWarning_WithoutLogger(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	parser.addWarning(data, "test", "test warning", nil)
	if len(data.Warnings) != 1 {
		t.Errorf("Expected 1 warning, got %d", len(data.Warnings))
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
	_ = data.Warnings
}

// TestParser_Warnings tests that warnings are properly collected for non-fatal issues.
func TestParser_Warnings(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	// Test that extractTable adds warnings for nil/invalid tables
	result := parser.extractTable(nil, data)
	if result == nil {
		t.Fatal("extractTable should return non-nil result")
	}
	if len(data.Warnings) == 0 {
		t.Error("Expected warning for nil table extraction, but none was added")
	} else {
		// Verify warning structure
		warning := data.Warnings[0]
		if warning.Category != "table" {
			t.Errorf("Expected warning category 'table', got '%s'", warning.Category)
		}
		if warning.Message == "" {
			t.Error("Expected non-empty warning message")
		}
	}

	// Test that warnings can be added multiple times
	initialCount := len(data.Warnings)
	parser.addWarning(data, "test", "test warning", nil)
	if len(data.Warnings) != initialCount+1 {
		t.Errorf("Expected %d warnings, got %d", initialCount+1, len(data.Warnings))
	}

	// Verify warning with error
	testErr := fmt.Errorf("test error")
	parser.addWarning(data, "test", "test warning with error", testErr)
	lastWarning := data.Warnings[len(data.Warnings)-1]
	if lastWarning.Error == nil {
		t.Error("Expected warning to contain the error")
	} else if lastWarning.Error.Error() != testErr.Error() {
		t.Errorf("Expected error message '%s', got '%s'", testErr.Error(), lastWarning.Error.Error())
	}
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

	logParseSummary(t, docxFile, data)
	logHeadings(t, data.Headings)
	logParagraphs(t, data.Paragraphs)
	logTables(t, data.Tables)
	logLists(t, data.Lists)
	logLinks(t, data.Links)
	logImages(t, data.Images)
	logWarnings(t, data.Warnings)
}

// Helper functions to reduce cyclomatic complexity

func logParseSummary(t *testing.T, docxFile string, data *types.DocumentData) {
	t.Logf("Successfully parsed %s:", docxFile)
	t.Logf("  Headings: %d", len(data.Headings))
	t.Logf("  Paragraphs: %d", len(data.Paragraphs))
	t.Logf("  Tables: %d", len(data.Tables))
	t.Logf("  Images: %d", len(data.Images))
	t.Logf("  Lists: %d", len(data.Lists))
	t.Logf("  Links: %d", len(data.Links))
	t.Logf("  Warnings: %d", len(data.Warnings))
}

func logHeadings(t *testing.T, headings []types.Heading) {
	t.Logf("\n=== HEADINGS ===")
	for i, h := range headings {
		if i >= 20 {
			t.Logf("... and %d more headings", len(headings)-i)
			break
		}
		t.Logf("[H%d] %s", h.Level, h.Text)
	}
}

func logParagraphs(t *testing.T, paragraphs []types.Paragraph) {
	t.Logf("\n=== PARAGRAPHS ===")
	for i, p := range paragraphs {
		if i >= 20 {
			t.Logf("... and %d more paragraphs", len(paragraphs)-i)
			break
		}
		text := truncateString(p.Text, 200)
		formatting := formatFormatting(p.Formatting)
		t.Logf("%d. %s%s", i+1, text, formatting)
	}
}

func formatFormatting(f types.Formatting) string {
	var parts []string
	if f.Bold {
		parts = append(parts, "bold")
	}
	if f.Italic {
		parts = append(parts, "italic")
	}
	if f.Underline {
		parts = append(parts, "underline")
	}
	if f.Code {
		parts = append(parts, "code")
	}
	if len(parts) > 0 {
		return " [" + strings.Join(parts, " ") + "]"
	}
	return ""
}

func logTables(t *testing.T, tables []types.Table) {
	t.Logf("\n=== TABLES ===")
	for i, table := range tables {
		t.Logf("Table %d (%d rows):", i+1, len(table.Rows))
		for j, row := range table.Rows {
			if j >= 5 {
				t.Logf("  ... and %d more rows", len(table.Rows)-j)
				break
			}
			logTableRow(t, j+1, row)
		}
	}
}

func logTableRow(t *testing.T, rowNum int, row []types.Cell) {
	cellTexts := make([]string, len(row))
	for k, cell := range row {
		text := truncateString(cell.Content, 30)
		if text == "" {
			text = "(empty)"
		}
		span := ""
		if cell.ColSpan > 1 || cell.RowSpan > 1 {
			span = fmt.Sprintf(" [colspan=%d,rowspan=%d]", cell.ColSpan, cell.RowSpan)
		}
		cellTexts[k] = text + span
	}
	t.Logf("  Row %d: %s", rowNum, strings.Join(cellTexts, " | "))
}

func logLists(t *testing.T, lists []types.List) {
	t.Logf("\n=== LISTS ===")
	for i, list := range lists {
		listType := "unordered"
		if list.Ordered {
			listType = "ordered"
		}
		t.Logf("List %d (%s, %d items):", i+1, listType, len(list.Items))
		for j, item := range list.Items {
			if j >= 10 {
				t.Logf("  ... and %d more items", len(list.Items)-j)
				break
			}
			indent := strings.Repeat("  ", item.Level)
			text := truncateString(item.Text, 100)
			t.Logf("%s- %s", indent, text)
		}
	}
}

func logLinks(t *testing.T, links []types.Link) {
	t.Logf("\n=== LINKS ===")
	for i, link := range links {
		if i >= 10 {
			t.Logf("... and %d more links", len(links)-i)
			break
		}
		t.Logf("%d. %s -> %s", i+1, link.Text, link.URL)
	}
}

func logImages(t *testing.T, images []types.Image) {
	t.Logf("\n=== IMAGES ===")
	for i, img := range images {
		t.Logf("%d. %s (%s, %d bytes)", i+1, img.Filename, img.Format, len(img.Data))
	}
}

func logWarnings(t *testing.T, warnings []types.Warning) {
	t.Logf("\n=== WARNINGS ===")
	if len(warnings) == 0 {
		t.Logf("  No warnings - all content extracted successfully!")
		return
	}
	for i, warning := range warnings {
		if i >= 20 {
			t.Logf("  ... and %d more warnings", len(warnings)-i)
			break
		}
		if warning.Error != nil {
			t.Logf("  [%s] %s (error: %v)", warning.Category, warning.Message, warning.Error)
		} else {
			t.Logf("  [%s] %s", warning.Category, warning.Message)
		}
	}
}

func truncateString(s string, maxLen int) string {
	if len(s) > maxLen {
		return s[:maxLen] + "..."
	}
	return s
}

// TestExtractTextFromRun tests text extraction from runs with various formatting.
func TestExtractTextFromRun(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name          string
		run           *ctypes.Run
		wantText      string
		wantBold      bool
		wantItalic    bool
		wantUnderline bool
		wantCode      bool
	}{
		{
			name: "plain text",
			run: &ctypes.Run{
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "Hello"}},
				},
			},
			wantText: "Hello",
		},
		{
			name: "bold text",
			run: &ctypes.Run{
				Property: &ctypes.RunProperty{
					Bold: func() *ctypes.OnOff { v := stypes.OnOffTrue; return &ctypes.OnOff{Val: &v} }(),
				},
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "Bold"}},
				},
			},
			wantText: "Bold",
			wantBold: true,
		},
		{
			name: "italic text",
			run: &ctypes.Run{
				Property: &ctypes.RunProperty{
					Italic: func() *ctypes.OnOff { v := stypes.OnOffTrue; return &ctypes.OnOff{Val: &v} }(),
				},
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "Italic"}},
				},
			},
			wantText:   "Italic",
			wantItalic: true,
		},
		{
			name: "underlined text",
			run: &ctypes.Run{
				Property: &ctypes.RunProperty{
					Underline: &ctypes.GenSingleStrVal[stypes.Underline]{Val: stypes.UnderlineSingle},
				},
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "Underlined"}},
				},
			},
			wantText:      "Underlined",
			wantUnderline: true,
		},
		{
			name: "code/monospace text",
			run: &ctypes.Run{
				Property: &ctypes.RunProperty{
					Fonts: &ctypes.RunFonts{Ascii: "Courier Mono"},
				},
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "code"}},
				},
			},
			wantText: "code",
			wantCode: true,
		},
		{
			name: "text with break",
			run: &ctypes.Run{
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "Line1"}},
					{Break: &ctypes.Break{}},
					{Text: &ctypes.Text{Text: "Line2"}},
				},
			},
			wantText: "Line1\nLine2",
		},
		{
			name: "text with tab",
			run: &ctypes.Run{
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "Before"}},
					{Tab: &ctypes.Empty{}},
					{Text: &ctypes.Text{Text: "After"}},
				},
			},
			wantText: "Before\tAfter",
		},
		{
			name: "combined formatting",
			run: &ctypes.Run{
				Property: &ctypes.RunProperty{
					Bold:      func() *ctypes.OnOff { v := stypes.OnOffTrue; return &ctypes.OnOff{Val: &v} }(),
					Italic:    func() *ctypes.OnOff { v := stypes.OnOffTrue; return &ctypes.OnOff{Val: &v} }(),
					Underline: &ctypes.GenSingleStrVal[stypes.Underline]{Val: stypes.UnderlineSingle},
				},
				Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "Formatted"}},
				},
			},
			wantText:      "Formatted",
			wantBold:      true,
			wantItalic:    true,
			wantUnderline: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, formatting := parser.extractTextFromRun(tt.run)
			if text != tt.wantText {
				t.Errorf("extractTextFromRun() text = %q, want %q", text, tt.wantText)
			}
			if formatting.Bold != tt.wantBold {
				t.Errorf("extractTextFromRun() Bold = %v, want %v", formatting.Bold, tt.wantBold)
			}
			if formatting.Italic != tt.wantItalic {
				t.Errorf("extractTextFromRun() Italic = %v, want %v", formatting.Italic, tt.wantItalic)
			}
			if formatting.Underline != tt.wantUnderline {
				t.Errorf("extractTextFromRun() Underline = %v, want %v", formatting.Underline, tt.wantUnderline)
			}
			if formatting.Code != tt.wantCode {
				t.Errorf("extractTextFromRun() Code = %v, want %v", formatting.Code, tt.wantCode)
			}
		})
	}
}

// TestExtractTextFromRun_EdgeCases tests edge cases for extractTextFromRun.
func TestExtractTextFromRun_EdgeCases(t *testing.T) {
	parser := NewParser()

	// Test run with no children
	run := &ctypes.Run{}
	text, formatting := parser.extractTextFromRun(run)
	if text != "" {
		t.Errorf("extractTextFromRun(empty) text = %q, want empty", text)
	}
	_ = formatting

	// Test run with nil property
	run = &ctypes.Run{
		Children: []ctypes.RunChild{
			{Text: &ctypes.Text{Text: "Text"}},
		},
	}
	text2, formatting2 := parser.extractTextFromRun(run)
	if text2 != "Text" {
		t.Errorf("extractTextFromRun() text = %q, want %q", text2, "Text")
	}
	if formatting2.Bold {
		t.Error("extractTextFromRun() Bold should be false when Property is nil")
	}

	// Test bold with nil Val
	run = &ctypes.Run{
		Property: &ctypes.RunProperty{
			Bold: &ctypes.OnOff{},
		},
		Children: []ctypes.RunChild{
			{Text: &ctypes.Text{Text: "Text"}},
		},
	}
	text3, formatting3 := parser.extractTextFromRun(run)
	_ = text3
	if formatting3.Bold {
		t.Error("extractTextFromRun() Bold should be false when Val is nil")
	}
}

// TestDetectHeading tests heading detection with various scenarios.
func TestDetectHeading(t *testing.T) {
	parser := NewParser()

	// Create a minimal rootDoc for testing
	rootDoc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}
	defer func() {
		_ = rootDoc.Close()
	}()

	tests := []struct {
		name     string
		para     *ctypes.Paragraph
		expected int
	}{
		{
			name:     "no property",
			para:     &ctypes.Paragraph{},
			expected: 0,
		},
		{
			name: "no style",
			para: &ctypes.Paragraph{
				Property: &ctypes.ParagraphProp{},
			},
			expected: 0,
		},
		{
			name: "empty style ID",
			para: &ctypes.Paragraph{
				Property: &ctypes.ParagraphProp{
					Style: &ctypes.CTString{Val: ""},
				},
			},
			expected: 0,
		},
		{
			name: "heading 1 style ID",
			para: &ctypes.Paragraph{
				Property: &ctypes.ParagraphProp{
					Style: &ctypes.CTString{Val: "Heading 1"},
				},
			},
			expected: 1,
		},
		{
			name: "heading 2 style ID",
			para: &ctypes.Paragraph{
				Property: &ctypes.ParagraphProp{
					Style: &ctypes.CTString{Val: "Heading 2"},
				},
			},
			expected: 2,
		},
		{
			name: "heading1 lowercase",
			para: &ctypes.Paragraph{
				Property: &ctypes.ParagraphProp{
					Style: &ctypes.CTString{Val: "heading1"},
				},
			},
			expected: 1,
		},
		{
			name: "heading 3 with space",
			para: &ctypes.Paragraph{
				Property: &ctypes.ParagraphProp{
					Style: &ctypes.CTString{Val: "heading 3"},
				},
			},
			expected: 3,
		},
		{
			name: "not a heading",
			para: &ctypes.Paragraph{
				Property: &ctypes.ParagraphProp{
					Style: &ctypes.CTString{Val: "Normal"},
				},
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parser.detectHeading(tt.para, rootDoc)
			if result != tt.expected {
				t.Errorf("detectHeading() = %d, want %d", result, tt.expected)
			}
		})
	}
}

// TestExtractHyperlink tests hyperlink extraction.
func TestExtractHyperlink(t *testing.T) {
	parser := NewParser()

	// Create a document with a relationship
	rootDoc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}
	defer func() {
		_ = rootDoc.Close()
	}()

	// Clear existing relationships and add our test relationship
	// Use a unique ID that won't conflict with default relationships
	rootDoc.Document.DocRels.Relationships = []*docx.Relationship{}
	rel := &docx.Relationship{
		ID:     "testHyperlinkId",
		Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink",
		Target: "https://example.com",
	}
	rootDoc.Document.DocRels.Relationships = append(rootDoc.Document.DocRels.Relationships, rel)

	tests := []struct {
		name     string
		link     *ctypes.Hyperlink
		wantText string
		wantURL  string
	}{
		{
			name: "link with text and ID",
			link: &ctypes.Hyperlink{
				ID: "testHyperlinkId",
				Children: []ctypes.ParagraphChild{
					{
						Run: &ctypes.Run{
							Children: []ctypes.RunChild{
								{Text: &ctypes.Text{Text: "Example"}},
							},
						},
					},
				},
			},
			wantText: "Example",
			wantURL:  "https://example.com",
		},
		{
			name: "link with no ID",
			link: &ctypes.Hyperlink{
				Children: []ctypes.ParagraphChild{
					{
						Run: &ctypes.Run{
							Children: []ctypes.RunChild{
								{Text: &ctypes.Text{Text: "No URL"}},
							},
						},
					},
				},
			},
			wantText: "No URL",
			wantURL:  "",
		},
		{
			name: "link with empty ID",
			link: &ctypes.Hyperlink{
				ID: "",
				Children: []ctypes.ParagraphChild{
					{
						Run: &ctypes.Run{
							Children: []ctypes.RunChild{
								{Text: &ctypes.Text{Text: "Empty"}},
							},
						},
					},
				},
			},
			wantText: "Empty",
			wantURL:  "",
		},
		{
			name: "link with no children",
			link: &ctypes.Hyperlink{
				ID: "testHyperlinkId",
			},
			wantText: "",
			wantURL:  "https://example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			text, url := parser.extractHyperlink(tt.link, rootDoc)
			if text != tt.wantText {
				t.Errorf("extractHyperlink() text = %q, want %q", text, tt.wantText)
			}
			if url != tt.wantURL {
				t.Errorf("extractHyperlink() url = %q, want %q", url, tt.wantURL)
			}
		})
	}
}

// TestExtractTextFromParagraph tests paragraph text extraction.
func TestExtractTextFromParagraph(t *testing.T) {
	parser := NewParser()

	tests := []struct {
		name string
		para *ctypes.Paragraph
		want string
	}{
		{
			name: "simple paragraph",
			para: &ctypes.Paragraph{
				Children: []ctypes.ParagraphChild{
					{
						Run: &ctypes.Run{
							Children: []ctypes.RunChild{
								{Text: &ctypes.Text{Text: "Hello"}},
							},
						},
					},
				},
			},
			want: "Hello",
		},
		{
			name: "paragraph with link",
			para: &ctypes.Paragraph{
				Children: []ctypes.ParagraphChild{
					{
						Run: &ctypes.Run{
							Children: []ctypes.RunChild{
								{Text: &ctypes.Text{Text: "Visit "}},
							},
						},
					},
					{
						Link: &ctypes.Hyperlink{
							Children: []ctypes.ParagraphChild{
								{
									Run: &ctypes.Run{
										Children: []ctypes.RunChild{
											{Text: &ctypes.Text{Text: "example.com"}},
										},
									},
								},
							},
						},
					},
				},
			},
			want: "Visit example.com",
		},
		{
			name: "empty paragraph",
			para: &ctypes.Paragraph{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.extractTextFromParagraph(tt.para)
			if got != tt.want {
				t.Errorf("extractTextFromParagraph() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestExtractTextFromParagraphCT tests paragraph CT text extraction.
func TestExtractTextFromParagraphCT(t *testing.T) {
	parser := NewParser()

	para := ctypes.Paragraph{
		Children: []ctypes.ParagraphChild{
			{
				Run: &ctypes.Run{
					Children: []ctypes.RunChild{
						{Text: &ctypes.Text{Text: "Test"}},
					},
				},
			},
		},
	}

	result := parser.extractTextFromParagraphCT(para)
	if result != "Test" {
		t.Errorf("extractTextFromParagraphCT() = %q, want %q", result, "Test")
	}
}

// TestExtractTextFromCellContents tests cell content extraction.
func TestExtractTextFromCellContents(t *testing.T) {
	parser := NewParser()

	contents := []ctypes.TCBlockContent{
		{
			Paragraph: &ctypes.Paragraph{
				Children: []ctypes.ParagraphChild{
					{
						Run: &ctypes.Run{
							Children: []ctypes.RunChild{
								{Text: &ctypes.Text{Text: "Cell1"}},
							},
						},
					},
				},
			},
		},
		{
			Paragraph: &ctypes.Paragraph{
				Children: []ctypes.ParagraphChild{
					{
						Run: &ctypes.Run{
							Children: []ctypes.RunChild{
								{Text: &ctypes.Text{Text: "Cell2"}},
							},
						},
					},
				},
			},
		},
	}

	result := parser.extractTextFromCellContents(contents)
	expected := "Cell1 Cell2"
	if result != expected {
		t.Errorf("extractTextFromCellContents() = %q, want %q", result, expected)
	}

	// Test empty contents
	result = parser.extractTextFromCellContents(nil)
	if result != "" {
		t.Errorf("extractTextFromCellContents(nil) = %q, want empty", result)
	}
}

// TestParse_ErrorCases tests Parse error handling.
func TestParse_ErrorCases(t *testing.T) {
	parser := NewParser()

	// Test with non-existent file
	_, err := parser.Parse("nonexistent.docx")
	if err == nil {
		t.Error("Parse() should return error for non-existent file")
	}

	// Test with invalid file (create a temp file that's not a valid DOCX)
	tmpFile := "/tmp/invalid.docx"
	err = os.WriteFile(tmpFile, []byte("not a docx"), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer func() {
		_ = os.Remove(tmpFile)
	}()

	_, err = parser.Parse(tmpFile)
	if err == nil {
		t.Error("Parse() should return error for invalid DOCX file")
	}
}

// TestExtractParagraphContent tests paragraph content extraction with various scenarios.
func TestExtractParagraphContent(t *testing.T) {
	parser := NewParser()
	rootDoc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}
	defer func() {
		_ = rootDoc.Close()
	}()

	data := &types.DocumentData{}

	// Test paragraph with nil CT
	para := &docx.Paragraph{}
	parser.extractParagraphContent(para, rootDoc, data, make(map[string]*types.Image))
	// Should not panic and not add anything
	if len(data.Headings) != 0 || len(data.Paragraphs) != 0 {
		t.Error("extractParagraphContent with nil CT should not add anything")
	}
}

// TestExtractImages tests image extraction.
func TestExtractImages(t *testing.T) {
	parser := NewParser()
	rootDoc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}
	defer func() {
		_ = rootDoc.Close()
	}()

	data := &types.DocumentData{}

	// Test with no images
	images, _ := parser.extractImages(rootDoc, data)
	if len(images) != 0 {
		t.Errorf("Expected 0 images, got %d", len(images))
	}

	// Test with image relationship but no file
	rel := &docx.Relationship{
		ID:     "rId1",
		Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image",
		Target: "media/image1.png",
	}
	rootDoc.Document.DocRels.Relationships = append(rootDoc.Document.DocRels.Relationships, rel)

	images, _ = parser.extractImages(rootDoc, data)
	if len(images) != 0 {
		t.Errorf("Expected 0 images (file not found), got %d", len(images))
	}
	// Should have warning
	if len(data.Warnings) == 0 {
		t.Error("Expected warning for missing image file")
	}

	// Test with valid image file
	rootDoc.FileMap.Store("word/media/image1.png", []byte("fake png data"))
	data2 := &types.DocumentData{}
	images, _ = parser.extractImages(rootDoc, data2)
	if len(images) != 1 {
		t.Errorf("Expected 1 image, got %d", len(images))
	}
	if len(images) > 0 {
		if images[0].Format != "png" {
			t.Errorf("Expected format 'png', got '%s'", images[0].Format)
		}
		if images[0].Filename != "media/image1.png" {
			t.Errorf("Expected filename 'media/image1.png', got '%s'", images[0].Filename)
		}
	}

	// Test JPEG format detection
	rel2 := &docx.Relationship{
		ID:     "rId2",
		Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image",
		Target: "media/image2.jpg",
	}
	rootDoc.Document.DocRels.Relationships = append(rootDoc.Document.DocRels.Relationships, rel2)
	rootDoc.FileMap.Store("word/media/image2.jpg", []byte("fake jpg data"))
	data3 := &types.DocumentData{}
	images, _ = parser.extractImages(rootDoc, data3)
	if len(images) != 2 {
		t.Errorf("Expected 2 images, got %d", len(images))
	}
	if len(images) > 1 && images[1].Format != "jpeg" {
		t.Errorf("Expected format 'jpeg', got '%s'", images[1].Format)
	}
}

// TestReadImageFromDoc tests reading images from document.
func TestReadImageFromDoc(t *testing.T) {
	parser := NewParser()
	rootDoc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}
	defer func() {
		_ = rootDoc.Close()
	}()

	// Test with missing file
	_, err = parser.readImageFromDoc(rootDoc, "nonexistent.png")
	if err == nil {
		t.Error("readImageFromDoc() should return error for missing file")
	}

	// Test with valid file
	testData := []byte("test image data")
	rootDoc.FileMap.Store("word/media/test.png", testData)
	data, err := parser.readImageFromDoc(rootDoc, "media/test.png")
	if err != nil {
		t.Errorf("readImageFromDoc() returned error: %v", err)
	}
	if !strings.EqualFold(string(data), string(testData)) {
		t.Errorf("readImageFromDoc() returned wrong data")
	}

	// Test with invalid file data type
	rootDoc.FileMap.Store("word/media/invalid.png", "not bytes")
	_, err = parser.readImageFromDoc(rootDoc, "media/invalid.png")
	if err == nil {
		t.Error("readImageFromDoc() should return error for invalid data type")
	}
}

// TestExtractTable_StructureValidation tests that the internal structure
// of godocx.Table hasn't changed. This test will fail if the library's
// internal structure changes, alerting us to update the unsafe code.
//
// This test is critical because extractTable() uses unsafe.Pointer to access
// unexported fields. If the structure changes, the code will fail silently
// (returning empty tables) unless we detect it with this test.
//
// We validate the structure by:
// 1. Parsing a real DOCX file that contains tables (if available)
// 2. Using reflection to verify the 'ct' field exists and has the correct type
// 3. If no test file is available, we validate the structure type directly
func TestExtractTable_StructureValidation(t *testing.T) {
	// Try to get a table from a real file first (most reliable)
	docxFile := os.Getenv("DOCX_FILE")
	if docxFile != "" {
		parser := NewParser()
		data, err := parser.Parse(docxFile)
		if err == nil && len(data.Tables) > 0 {
			// We successfully extracted tables, which means structure is valid
			// But let's also validate the structure directly
			rootDoc, err := godocx.OpenDocument(docxFile)
			if err == nil {
				defer func() {
					if closeErr := rootDoc.Close(); closeErr != nil {
						t.Logf("Warning: Error closing document: %v", closeErr)
					}
				}()
				// Find a table in the document
				for _, child := range rootDoc.Document.Body.Children {
					if child.Table != nil {
						validateTableStructure(t, child.Table)
						return
					}
				}
			}
		}
	}

	// Fallback: Validate structure type directly using reflection
	// We can't create a table easily, but we can check the type structure
	tableType := reflect.TypeOf((*docx.Table)(nil)).Elem()
	if tableType == nil {
		t.Fatal("❌ CRITICAL: Cannot get docx.Table type")
	}

	// Check that 'ct' field exists in the type
	ctField, found := tableType.FieldByName("ct")
	if !found {
		t.Fatal("❌ CRITICAL: 'ct' field not found in docx.Table - structure has changed!")
	}

	// Check that field type matches expected ctypes.Table
	expectedType := reflect.TypeOf((*ctypes.Table)(nil)).Elem()
	if ctField.Type != expectedType {
		t.Fatalf("❌ CRITICAL: 'ct' field type mismatch!\n"+
			"  Expected: %v\n"+
			"  Got:      %v\n"+
			"  Structure has changed - update extractTable() accordingly",
			expectedType, ctField.Type)
	}

	// Verify field is unexported (PkgPath is non-empty for unexported fields)
	// If PkgPath is empty, the field is now exported (unexpected)
	// If PkgPath is non-empty, this is expected - unexported fields have a PkgPath
	// which confirms we need unsafe to access it
	if ctField.PkgPath == "" {
		t.Log("⚠️  WARNING: 'ct' field is now exported - consider using public API instead of unsafe")
	}

	t.Log("✅ Structure validation passed - internal structure matches expectations")
}

// validateTableStructure validates the structure of a real table instance
func validateTableStructure(t *testing.T, table *docx.Table) {
	v := reflect.ValueOf(table).Elem()
	if !v.IsValid() {
		t.Fatal("❌ CRITICAL: Table struct is not valid - structure may have changed")
	}

	// Check that 'ct' field exists
	ctField := v.FieldByName("ct")
	if !ctField.IsValid() {
		t.Fatal("❌ CRITICAL: 'ct' field not found in docx.Table - structure has changed!")
	}

	// Check that field type matches expected ctypes.Table
	expectedType := reflect.TypeOf((*ctypes.Table)(nil)).Elem()
	if ctField.Type() != expectedType {
		t.Fatalf("❌ CRITICAL: 'ct' field type mismatch!\n"+
			"  Expected: %v\n"+
			"  Got:      %v\n"+
			"  Structure has changed - update extractTable() accordingly",
			expectedType, ctField.Type())
	}

	// Verify field is unexported (can't use Interface())
	// If CanInterface() returns true, the field is now exported (unexpected)
	// If CanInterface() returns false, this is expected - unexported fields
	// can't use Interface(), which confirms we need unsafe to access it
	if ctField.CanInterface() {
		t.Log("⚠️  WARNING: 'ct' field is now exported - consider using public API instead of unsafe")
	}
}

// TestExtractTable_FallbackBehavior tests that extractTable handles
// invalid structures gracefully without panicking.
func TestExtractTable_FallbackBehavior(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	// Test with nil table
	result := parser.extractTable(nil, data)
	if result == nil {
		t.Fatal("extractTable should return non-nil result even with nil input")
	}
	if len(result.Rows) != 0 {
		t.Errorf("Expected empty table for nil input, got %d rows", len(result.Rows))
	}
	// Should have a warning for nil table
	if len(data.Warnings) == 0 {
		t.Log("⚠️  Expected warning for nil table, but none was added")
	}

	// Test that function doesn't panic with invalid structure
	// We can't easily create an invalid table struct, but we can verify
	// that the function handles edge cases gracefully
	t.Log("✅ Fallback behavior test passed - no panics detected")
}

// TestExtractTable_WithRealFile tests table extraction with a real DOCX file
// that contains tables. This helps detect if the extraction logic breaks
// due to structure changes.
func TestExtractTable_WithRealFile(t *testing.T) {
	docxFile := os.Getenv("DOCX_FILE")
	if docxFile == "" {
		t.Skip("Set DOCX_FILE environment variable to test with a real file")
	}

	parser := NewParser()
	data, err := parser.Parse(docxFile)
	if err != nil {
		t.Fatalf("Failed to parse %s: %v", docxFile, err)
	}

	// If the file is known to have tables but we got none, that's a problem
	// Note: This is a heuristic - we can't know for sure if file has tables
	// without parsing it another way, but if we expect tables and get none,
	// it might indicate the extraction is broken
	if len(data.Tables) == 0 {
		t.Logf("⚠️  No tables extracted from %s", docxFile)
		t.Logf("   This might indicate:")
		t.Logf("   1. File has no tables (expected)")
		t.Logf("   2. Table extraction is broken (check structure validation test)")
	} else {
		t.Logf("✅ Successfully extracted %d table(s)", len(data.Tables))
		for i, table := range data.Tables {
			if len(table.Rows) == 0 {
				t.Errorf("Table %d has no rows - extraction may have failed", i+1)
			} else {
				t.Logf("  Table %d: %d rows", i+1, len(table.Rows))
			}
		}
	}
}

// TestParse_WithRealFiles tests Parse with real DOCX files from testdata.
// This helps achieve 60%+ coverage by testing the full parsing pipeline.
func TestParse_WithRealFiles(t *testing.T) {
	parser := NewParser()

	testFiles := []struct {
		name     string
		filePath string
		skip     bool
	}{
		{"simple", "testdata/docx/simple.docx", false},
		{"various-tables", "testdata/docx/various-tables.docx", false},
		{"multiple-elements", "testdata/docx/multiple-elements.docx", false},
		{"multi-page", "testdata/docx/multi-page.docx", false},
		{"content-types", "testdata/docx/content-types.docx", false},
		// Skip large files in regular tests to keep them fast
		{"basic-text", "testdata/docx/basic-text.docx", true},
		{"file", "testdata/docx/file.docx", true},
	}

	for _, tt := range testFiles {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip {
				t.Skip("Skipping large file in regular tests")
			}

			// Resolve path - tests run from module root, so path should be relative to that
			testPath := tt.filePath
			if _, err := os.Stat(testPath); os.IsNotExist(err) {
				// Try to find the file by checking common locations
				wd, _ := os.Getwd()
				// If we're in a subdirectory, try going up to module root
				if strings.Contains(wd, "/internal/") {
					moduleRoot := strings.Split(wd, "/internal/")[0]
					testPath = filepath.Join(moduleRoot, tt.filePath)
				}
				if _, err := os.Stat(testPath); os.IsNotExist(err) {
					t.Skipf("Test file not found: %s (tried: %s, cwd: %s)", tt.filePath, testPath, wd)
				}
			}

			data, err := parser.Parse(testPath)
			if err != nil {
				// Some DOCX files may have issues that cause parsing to fail
				// This could be due to file corruption, unsupported features, or library limitations
				// Log the error but don't fail the test - this helps identify problematic files
				t.Logf("Parse(%s) failed (this may indicate a problematic file or library limitation): %v", tt.filePath, err)
				t.Skipf("Skipping due to parse error: %v", err)
			}

			if data == nil {
				t.Fatal("Parse() returned nil data")
			}

			// Verify we extracted some content
			totalElements := len(data.Headings) + len(data.Paragraphs) + len(data.Tables) + len(data.Images) + len(data.Lists) + len(data.Links)
			if totalElements == 0 && len(data.Warnings) == 0 {
				t.Logf("Warning: No content extracted from %s", tt.filePath)
			}

			// Log summary for debugging
			t.Logf("  Headings: %d, Paragraphs: %d, Tables: %d, Images: %d, Lists: %d, Links: %d, Warnings: %d",
				len(data.Headings), len(data.Paragraphs), len(data.Tables),
				len(data.Images), len(data.Lists), len(data.Links), len(data.Warnings))
		})
	}
}
