package markdown

import (
	"strings"
	"testing"

	"github.com/edamplified/go2markdown/internal/types"
)

func TestNewGenerator(t *testing.T) {
	gen := NewGenerator("images")
	if gen == nil {
		t.Fatal("NewGenerator() returned nil")
	}
	if gen.ImageBasePath != "images" {
		t.Errorf("ImageBasePath = %q, want %q", gen.ImageBasePath, "images")
	}
	if gen.EscapeHTML {
		t.Error("EscapeHTML should be false by default")
	}
}

func TestGenerate_NilData(t *testing.T) {
	gen := NewGenerator("images")
	_, err := gen.Generate(nil)
	if err == nil {
		t.Error("Generate with nil data should return an error")
	}
}

func TestGenerate_EmptyData(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{}
	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate with empty data returned error: %v", err)
	}
	if result != "" {
		t.Errorf("Generate with empty data returned %q, want empty string", result)
	}
}

func TestGenerate_Headings(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Headings: []types.Heading{
			{Level: 1, Text: "Introduction"},
			{Level: 2, Text: "Getting Started"},
			{Level: 3, Text: "Details"},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	expected := "# Introduction\n\n## Getting Started\n\n### Details\n\n"
	if result != expected {
		t.Errorf("Generate() = %q, want %q", result, expected)
	}
}

func TestGenerate_HeadingsWithSpecialCharacters(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Headings: []types.Heading{
			{Level: 1, Text: "Chapter #1: Introduction"},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	// # should be escaped
	if !strings.Contains(result, "\\#") {
		t.Error("Heading with # should escape the character")
	}
}

func TestGenerate_HeadingsInvalidLevel(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Headings: []types.Heading{
			{Level: 0, Text: "Level 0"},   // Should default to 1
			{Level: 7, Text: "Level 7"},   // Should cap at 6
			{Level: -1, Text: "Level -1"}, // Should default to 1
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	// Check that levels are clamped
	if !strings.Contains(result, "# Level 0") {
		t.Error("Level 0 should be clamped to 1")
	}
	if !strings.Contains(result, "###### Level 7") {
		t.Error("Level 7 should be clamped to 6")
	}
	if !strings.Contains(result, "# Level -1") {
		t.Error("Level -1 should be clamped to 1")
	}
}

func TestGenerate_EmptyHeading(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Headings: []types.Heading{
			{Level: 1, Text: ""},
			{Level: 2, Text: "   "}, // Whitespace only
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if result != "" {
		t.Errorf("Generate with empty headings returned %q, want empty", result)
	}
}

func TestGenerate_Paragraphs(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Paragraphs: []types.Paragraph{
			{Text: "This is a paragraph."},
			{Text: "Another paragraph."},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	expected := "This is a paragraph.\n\nAnother paragraph.\n\n"
	if result != expected {
		t.Errorf("Generate() = %q, want %q", result, expected)
	}
}

func TestGenerate_ParagraphsWithFormatting(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Paragraphs: []types.Paragraph{
			{Text: "Bold text", Formatting: types.Formatting{Bold: true}},
			{Text: "Italic text", Formatting: types.Formatting{Italic: true}},
			{Text: "Bold and italic", Formatting: types.Formatting{Bold: true, Italic: true}},
			{Text: "Underline text", Formatting: types.Formatting{Underline: true}},
			{Text: "Bold and underline", Formatting: types.Formatting{Bold: true, Underline: true}},
			{Text: "Italic and underline", Formatting: types.Formatting{Italic: true, Underline: true}},
			{Text: "Bold, italic and underline", Formatting: types.Formatting{Bold: true, Italic: true, Underline: true}},
			{Text: "Code text", Formatting: types.Formatting{Code: true}},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if !strings.Contains(result, "**Bold text**") {
		t.Error("Bold text should be formatted with **")
	}
	if !strings.Contains(result, "*Italic text*") {
		t.Error("Italic text should be formatted with *")
	}
	if !strings.Contains(result, "***Bold and italic***") {
		t.Error("Bold and italic should be formatted with ***")
	}
	if !strings.Contains(result, "<u>Underline text</u>") {
		t.Error("Underline text should be formatted with <u> tags")
	}
	if !strings.Contains(result, "<u>**Bold and underline**</u>") {
		t.Error("Bold and underline should be formatted with ** wrapped in <u>")
	}
	if !strings.Contains(result, "<u>*Italic and underline*</u>") {
		t.Error("Italic and underline should be formatted with * wrapped in <u>")
	}
	if !strings.Contains(result, "<u>***Bold, italic and underline***</u>") {
		t.Error("Bold, italic and underline should be formatted with *** wrapped in <u>")
	}
	if !strings.Contains(result, "`Code text`") {
		t.Error("Code text should be formatted with backticks")
	}
}

func TestGenerate_EmptyParagraphs(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Paragraphs: []types.Paragraph{
			{Text: ""},
			{Text: "   "}, // Whitespace only
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if result != "" {
		t.Errorf("Generate with empty paragraphs returned %q, want empty", result)
	}
}

func TestGenerate_Tables(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Tables: []types.Table{
			{
				Rows: [][]types.Cell{
					{
						{Content: "Header 1"},
						{Content: "Header 2"},
					},
					{
						{Content: "Cell 1"},
						{Content: "Cell 2"},
					},
				},
			},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	// Check for table structure
	if !strings.Contains(result, "| Header 1 | Header 2 |") {
		t.Error("Table should contain header row")
	}
	if !strings.Contains(result, "| --- | --- |") {
		t.Error("Table should contain separator row")
	}
	if !strings.Contains(result, "| Cell 1 | Cell 2 |") {
		t.Error("Table should contain data row")
	}
}

func TestGenerate_TablesWithSpecialCharacters(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Tables: []types.Table{
			{
				Rows: [][]types.Cell{
					{
						{Content: "Header | 1"},
						{Content: "Header\n2"},
					},
				},
			},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	// Pipes should be escaped
	if !strings.Contains(result, "\\|") {
		t.Error("Table cells with pipes should escape them")
	}
	// Newlines should be replaced with spaces
	if strings.Contains(result, "\n") && !strings.Contains(result, "---") {
		t.Error("Table cells with newlines should replace them with spaces")
	}
}

func TestGenerate_EmptyTable(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Tables: []types.Table{
			{Rows: [][]types.Cell{}},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if result != "" {
		t.Errorf("Generate with empty table returned %q, want empty", result)
	}
}

func TestGenerate_Images(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Images: []types.Image{
			{
				Filename: "image1.png",
				AltText:  "Test Image",
			},
			{
				Filename: "image2.jpg",
				AltText:  "",
			},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if !strings.Contains(result, "![Test Image](images/image1.png)") {
		t.Error("Image should be formatted correctly with alt text")
	}
	if !strings.Contains(result, "![image2.jpg](images/image2.jpg)") {
		t.Error("Image without alt text should use filename")
	}
}

func TestGenerate_ImagesWithoutBasePath(t *testing.T) {
	gen := NewGenerator("")
	data := &types.DocumentData{
		Images: []types.Image{
			{
				Filename: "image1.png",
				AltText:  "Test Image",
			},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if !strings.Contains(result, "![Test Image](image1.png)") {
		t.Error("Image without base path should use filename directly")
	}
}

func TestGenerate_ImagesWithSpecialCharacters(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Images: []types.Image{
			{
				Filename: "image1.png",
				AltText:  "Image with ] and !",
			},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	// ] and ! should be escaped in alt text
	if !strings.Contains(result, "\\]") || !strings.Contains(result, "\\!") {
		t.Error("Alt text with ] and ! should escape them")
	}
}

func TestGenerate_EmptyImage(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Images: []types.Image{
			{Filename: ""},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if result != "" {
		t.Errorf("Generate with empty image returned %q, want empty", result)
	}
}

func TestGenerate_Lists(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Lists: []types.List{
			{
				Ordered: false,
				Items: []types.ListItem{
					{Text: "Item 1", Level: 0},
					{Text: "Item 2", Level: 0},
				},
			},
			{
				Ordered: true,
				Items: []types.ListItem{
					{Text: "First item", Level: 0},
					{Text: "Second item", Level: 0},
				},
			},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if !strings.Contains(result, "- Item 1") {
		t.Error("Unordered list should use - marker")
	}
	if !strings.Contains(result, "1. First item") {
		t.Error("Ordered list should use numbered markers")
	}
}

func TestGenerate_NestedLists(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Lists: []types.List{
			{
				Ordered: false,
				Items: []types.ListItem{
					{Text: "Item 1", Level: 0},
					{Text: "Nested item", Level: 1},
					{Text: "Item 2", Level: 0},
				},
			},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if !strings.Contains(result, "  - Nested item") {
		t.Error("Nested list items should be indented")
	}
}

func TestGenerate_EmptyList(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Lists: []types.List{
			{Ordered: false, Items: []types.ListItem{}},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if result != "" {
		t.Errorf("Generate with empty list returned %q, want empty", result)
	}
}

func TestGenerate_Links(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Links: []types.Link{
			{Text: "Google", URL: "https://google.com"},
			{Text: "", URL: "https://example.com"},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if !strings.Contains(result, "[Google](https://google.com)") {
		t.Error("Link should be formatted correctly")
	}
	if !strings.Contains(result, "[https://example.com](https://example.com)") {
		t.Error("Link without text should use URL as text")
	}
}

func TestGenerate_EmptyLink(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Links: []types.Link{
			{Text: "Text", URL: ""},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	if result != "" {
		t.Errorf("Generate with empty link URL returned %q, want empty", result)
	}
}

func TestGenerate_ComplexDocument(t *testing.T) {
	gen := NewGenerator("images")
	data := &types.DocumentData{
		Headings: []types.Heading{
			{Level: 1, Text: "Document Title"},
		},
		Paragraphs: []types.Paragraph{
			{Text: "Introduction paragraph."},
		},
		Tables: []types.Table{
			{
				Rows: [][]types.Cell{
					{{Content: "Header"}, {Content: "Value"}},
					{{Content: "Data"}, {Content: "123"}},
				},
			},
		},
		Images: []types.Image{
			{Filename: "diagram.png", AltText: "Diagram"},
		},
		Lists: []types.List{
			{
				Ordered: false,
				Items:   []types.ListItem{{Text: "Item 1", Level: 0}},
			},
		},
		Links: []types.Link{
			{Text: "Link", URL: "https://example.com"},
		},
	}

	result, err := gen.Generate(data)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}

	// Check that all elements are present
	if !strings.Contains(result, "# Document Title") {
		t.Error("Heading should be present")
	}
	if !strings.Contains(result, "Introduction paragraph.") {
		t.Error("Paragraph should be present")
	}
	if !strings.Contains(result, "| Header | Value |") {
		t.Error("Table should be present")
	}
	if !strings.Contains(result, "![Diagram](images/diagram.png)") {
		t.Error("Image should be present")
	}
	if !strings.Contains(result, "- Item 1") {
		t.Error("List should be present")
	}
	if !strings.Contains(result, "[Link](https://example.com)") {
		t.Error("Link should be present")
	}
}

func TestFormatHeading(t *testing.T) {
	gen := NewGenerator("images")

	tests := []struct {
		name     string
		heading  types.Heading
		expected string
	}{
		{
			name:     "Level 1",
			heading:  types.Heading{Level: 1, Text: "Title"},
			expected: "# Title",
		},
		{
			name:     "Level 6",
			heading:  types.Heading{Level: 6, Text: "Subtitle"},
			expected: "###### Subtitle",
		},
		{
			name:     "Empty text",
			heading:  types.Heading{Level: 1, Text: ""},
			expected: "",
		},
		{
			name:     "Whitespace only",
			heading:  types.Heading{Level: 1, Text: "   "},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.formatHeading(tt.heading)
			if result != tt.expected {
				t.Errorf("formatHeading() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFormatParagraph(t *testing.T) {
	gen := NewGenerator("images")

	tests := []struct {
		name     string
		para     types.Paragraph
		expected string
	}{
		{
			name:     "Plain text",
			para:     types.Paragraph{Text: "Plain paragraph"},
			expected: "Plain paragraph",
		},
		{
			name:     "Bold",
			para:     types.Paragraph{Text: "Bold", Formatting: types.Formatting{Bold: true}},
			expected: "**Bold**",
		},
		{
			name:     "Italic",
			para:     types.Paragraph{Text: "Italic", Formatting: types.Formatting{Italic: true}},
			expected: "*Italic*",
		},
		{
			name:     "Code",
			para:     types.Paragraph{Text: "code", Formatting: types.Formatting{Code: true}},
			expected: "`code`",
		},
		{
			name:     "Underline",
			para:     types.Paragraph{Text: "Underline", Formatting: types.Formatting{Underline: true}},
			expected: "<u>Underline</u>",
		},
		{
			name:     "Bold and underline",
			para:     types.Paragraph{Text: "Bold-underline", Formatting: types.Formatting{Bold: true, Underline: true}},
			expected: "<u>**Bold-underline**</u>",
		},
		{
			name:     "Empty",
			para:     types.Paragraph{Text: ""},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.formatParagraph(tt.para)
			if result != tt.expected {
				t.Errorf("formatParagraph() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFormatTable(t *testing.T) {
	gen := NewGenerator("images")

	tests := []struct {
		name     string
		table    types.Table
		expected string
	}{
		{
			name: "Simple 2x2 table",
			table: types.Table{
				Rows: [][]types.Cell{
					{{Content: "H1"}, {Content: "H2"}},
					{{Content: "C1"}, {Content: "C2"}},
				},
			},
			expected: "| H1 | H2 |\n| --- | --- |\n| C1 | C2 |\n",
		},
		{
			name:     "Empty table",
			table:    types.Table{Rows: [][]types.Cell{}},
			expected: "",
		},
		{
			name: "Table with pipes in content",
			table: types.Table{
				Rows: [][]types.Cell{
					{{Content: "Header | 1"}},
				},
			},
			expected: "| Header \\| 1 |\n| --- |\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.formatTable(tt.table)
			if result != tt.expected {
				t.Errorf("formatTable() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFormatImage(t *testing.T) {
	gen := NewGenerator("images")

	tests := []struct {
		name     string
		image    types.Image
		expected string
	}{
		{
			name:     "With alt text",
			image:    types.Image{Filename: "img.png", AltText: "Alt"},
			expected: "![Alt](images/img.png)",
		},
		{
			name:     "Without alt text",
			image:    types.Image{Filename: "img.png", AltText: ""},
			expected: "![img.png](images/img.png)",
		},
		{
			name:     "Empty filename",
			image:    types.Image{Filename: ""},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.formatImage(tt.image)
			if result != tt.expected {
				t.Errorf("formatImage() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFormatList(t *testing.T) {
	gen := NewGenerator("images")

	tests := []struct {
		name     string
		list     types.List
		expected string
	}{
		{
			name: "Unordered list",
			list: types.List{
				Ordered: false,
				Items: []types.ListItem{
					{Text: "Item 1", Level: 0},
					{Text: "Item 2", Level: 0},
				},
			},
			expected: "- Item 1\n- Item 2",
		},
		{
			name: "Ordered list",
			list: types.List{
				Ordered: true,
				Items: []types.ListItem{
					{Text: "First", Level: 0},
					{Text: "Second", Level: 0},
				},
			},
			expected: "1. First\n2. Second",
		},
		{
			name:     "Empty list",
			list:     types.List{Ordered: false, Items: []types.ListItem{}},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.formatList(tt.list)
			if result != tt.expected {
				t.Errorf("formatList() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestFormatLink(t *testing.T) {
	gen := NewGenerator("images")

	tests := []struct {
		name     string
		link     types.Link
		expected string
	}{
		{
			name:     "With text",
			link:     types.Link{Text: "Link", URL: "https://example.com"},
			expected: "[Link](https://example.com)",
		},
		{
			name:     "Without text",
			link:     types.Link{Text: "", URL: "https://example.com"},
			expected: "[https://example.com](https://example.com)",
		},
		{
			name:     "Empty URL",
			link:     types.Link{Text: "Link", URL: ""},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.formatLink(tt.link)
			if result != tt.expected {
				t.Errorf("formatLink() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestApplyFormatting(t *testing.T) {
	gen := NewGenerator("images")

	tests := []struct {
		name       string
		text       string
		formatting types.Formatting
		expected   string
	}{
		{
			name:       "Plain text",
			text:       "text",
			formatting: types.Formatting{},
			expected:   "text",
		},
		{
			name:       "Bold",
			text:       "bold",
			formatting: types.Formatting{Bold: true},
			expected:   "**bold**",
		},
		{
			name:       "Italic",
			text:       "italic",
			formatting: types.Formatting{Italic: true},
			expected:   "*italic*",
		},
		{
			name:       "Bold and italic",
			text:       "both",
			formatting: types.Formatting{Bold: true, Italic: true},
			expected:   "***both***",
		},
		{
			name:       "Code",
			text:       "code",
			formatting: types.Formatting{Code: true},
			expected:   "`code`",
		},
		{
			name:       "Code takes precedence",
			text:       "code",
			formatting: types.Formatting{Code: true, Bold: true, Italic: true},
			expected:   "`code`",
		},
		{
			name:       "Underline",
			text:       "underlined",
			formatting: types.Formatting{Underline: true},
			expected:   "<u>underlined</u>",
		},
		{
			name:       "Bold and underline",
			text:       "bold-underline",
			formatting: types.Formatting{Bold: true, Underline: true},
			expected:   "<u>**bold-underline**</u>",
		},
		{
			name:       "Italic and underline",
			text:       "italic-underline",
			formatting: types.Formatting{Italic: true, Underline: true},
			expected:   "<u>*italic-underline*</u>",
		},
		{
			name:       "Bold, italic and underline",
			text:       "all-three",
			formatting: types.Formatting{Bold: true, Italic: true, Underline: true},
			expected:   "<u>***all-three***</u>",
		},
		{
			name:       "Underline with HTML characters",
			text:       "text <script>",
			formatting: types.Formatting{Underline: true},
			expected:   "<u>text &lt;script&gt;</u>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gen.applyFormatting(tt.text, tt.formatting)
			if result != tt.expected {
				t.Errorf("applyFormatting() = %q, want %q", result, tt.expected)
			}
		})
	}
}
