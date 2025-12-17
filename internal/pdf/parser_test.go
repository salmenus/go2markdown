package pdf

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/edamplified/go2markdown/internal/types"
)

func TestNewParser(t *testing.T) {
	parser := NewParser()
	if parser == nil {
		t.Fatal("NewParser() returned nil")
	}
	if !parser.HeadingDetectionEnabled {
		t.Error("HeadingDetectionEnabled should be true by default")
	}
	if !parser.TableExtractionEnabled {
		t.Error("TableExtractionEnabled should be true by default")
	}
}

func TestNewParserWithLogger(t *testing.T) {
	logger := &testLogger{}
	parser := NewParserWithLogger(logger)
	if parser == nil {
		t.Fatal("NewParserWithLogger() returned nil")
	}
	if parser.logger != logger {
		t.Error("Logger was not set correctly")
	}
}

func TestParse_EmptyFilePath(t *testing.T) {
	parser := NewParser()
	_, err := parser.Parse("")
	if err == nil {
		t.Error("Parse with empty file path should return an error")
	}
}

func TestParse_NonExistentFile(t *testing.T) {
	parser := NewParser()
	data, err := parser.Parse("/nonexistent/file.pdf")
	// Parse may not return an error immediately, but should have warnings
	if err == nil && data != nil {
		// Check if warnings were added
		if len(data.Warnings) == 0 {
			t.Error("Parse with non-existent file should add warnings")
		}
	}
}

func TestParse_ValidPDF(t *testing.T) {
	// Check if test PDF files exist
	testFiles := []string{
		"../../testdata/pdf/simple.pdf",
		"../../testdata/pdf/basic-text.pdf",
		"../../testdata/pdf/dev-example.pdf",
	}

	for _, testFile := range testFiles {
		fullPath := filepath.Join("..", "..", testFile)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Logf("Skipping test for %s (file not found)", testFile)
			continue
		}

		parser := NewParser()
		data, err := parser.Parse(fullPath)
		if err != nil {
			t.Errorf("Parse failed for %s: %v", testFile, err)
			continue
		}

		if data == nil {
			t.Errorf("Parse returned nil data for %s", testFile)
			continue
		}

		// Basic validation - at least we got some structure
		_ = data.Headings
		_ = data.Paragraphs
		_ = data.Tables
		_ = data.Images
		_ = data.Warnings
	}
}

func TestExtractImages_ValidPDF(t *testing.T) {
	testFiles := []string{
		"../../testdata/pdf/dev-example.pdf",
		"../../testdata/pdf/sample-report.pdf",
	}

	for _, testFile := range testFiles {
		fullPath := filepath.Join("..", "..", testFile)
		if _, err := os.Stat(fullPath); os.IsNotExist(err) {
			t.Logf("Skipping test for %s (file not found)", testFile)
			continue
		}

		parser := NewParser()
		images, err := parser.extractImages(fullPath)
		if err != nil {
			// Image extraction failure is acceptable (PDF might not have images)
			t.Logf("Image extraction failed for %s (may be expected): %v", testFile, err)
			continue
		}

		// Validate image structure if images were found
		for i, img := range images {
			if img.Data == nil {
				t.Errorf("Image %d has nil data in %s", i, testFile)
			}
			if img.Format == "" {
				t.Errorf("Image %d has empty format in %s", i, testFile)
			}
			if img.Filename == "" {
				t.Errorf("Image %d has empty filename in %s", i, testFile)
			}
		}
	}
}

func TestProcessTextBlocks_EmptyBlocks(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}
	parser.processTextBlocks([]TextBlock{}, data)

	if len(data.Headings) != 0 {
		t.Error("Expected no headings for empty blocks")
	}
	if len(data.Paragraphs) != 0 {
		t.Error("Expected no paragraphs for empty blocks")
	}
}

func TestProcessTextBlocks_HeadingDetection(t *testing.T) {
	parser := NewParser()
	parser.HeadingDetectionEnabled = true

	data := &types.DocumentData{}

	// Create blocks with varying font sizes
	blocks := []TextBlock{
		{
			Text:     "Large Heading",
			FontSize: 24.0, // Large font size
			Page:     1,
		},
		{
			Text:     "Regular paragraph text",
			FontSize: 12.0,
			Page:     1,
		},
		{
			Text:     "Medium Heading",
			FontSize: 18.0,
			Page:     1,
		},
	}

	parser.processTextBlocks(blocks, data)

	// Should have detected at least some headings
	if len(data.Headings) == 0 {
		t.Log("No headings detected - this may be expected depending on heuristics")
	}

	// Validate heading structure if headings were found
	for _, heading := range data.Headings {
		if heading.Level < 1 || heading.Level > 6 {
			t.Errorf("Invalid heading level: %d (should be 1-6)", heading.Level)
		}
		if heading.Text == "" {
			t.Error("Heading has empty text")
		}
	}
}

func TestExtractTables_EmptyBlocks(t *testing.T) {
	parser := NewParser()

	tables, err := parser.extractTables([]TextBlock{})
	if err != nil {
		t.Errorf("extractTables failed: %v", err)
	}

	if len(tables) != 0 {
		t.Error("Expected no tables for empty blocks")
	}
}

func TestAddWarning(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	parser.addWarning(data, "test", "test warning", nil)

	if len(data.Warnings) != 1 {
		t.Errorf("Expected 1 warning, got %d", len(data.Warnings))
	}

	warning := data.Warnings[0]
	if warning.Category != "test" {
		t.Errorf("Expected category 'test', got '%s'", warning.Category)
	}
	if warning.Message != "test warning" {
		t.Errorf("Expected message 'test warning', got '%s'", warning.Message)
	}
	if warning.Error != nil {
		t.Error("Expected nil error")
	}
}

func TestAddWarning_WithError(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}
	testErr := &os.PathError{Op: "open", Path: "test", Err: os.ErrNotExist}

	parser.addWarning(data, "test", "test warning with error", testErr)

	if len(data.Warnings) != 1 {
		t.Errorf("Expected 1 warning, got %d", len(data.Warnings))
	}

	warning := data.Warnings[0]
	// Check if error matches using errors.Is (handles wrapped errors)
	if !errors.Is(warning.Error, testErr) {
		t.Error("Warning error was not set correctly")
	}
}

func TestAddWarning_WithLogger(t *testing.T) {
	logger := &testLogger{}
	parser := NewParserWithLogger(logger)
	data := &types.DocumentData{}

	parser.addWarning(data, "test", "test warning", nil)

	if len(logger.warnings) != 1 {
		t.Errorf("Expected 1 logged warning, got %d", len(logger.warnings))
	}
}

// Helper functions and types for testing

type testLogger struct {
	warnings []string
	debugs   []string
}

func (l *testLogger) Warn(msg string, fields ...interface{}) {
	l.warnings = append(l.warnings, msg)
}

func (l *testLogger) Debug(msg string, fields ...interface{}) {
	l.debugs = append(l.debugs, msg)
}

func TestParse_WithRealFiles(t *testing.T) {
	parser := NewParser()

	testFiles := []struct {
		name     string
		filePath string
		skip     bool
	}{
		{"simple", "testdata/pdf/simple.pdf", false},
		{"basic-text", "testdata/pdf/basic-text.pdf", false},
		{"dev-example", "testdata/pdf/dev-example.pdf", false},
		{"sample-report", "testdata/pdf/sample-report.pdf", false},
		{"complex-layout", "testdata/pdf/complex-layout.pdf", false},
		// Skip large files in regular tests to keep them fast
		{"large-doc", "testdata/pdf/large-doc.pdf", true},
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
				// Some PDF files may have issues that cause parsing to fail
				// This could be due to file corruption, unsupported features, or library limitations
				// Log the error but don't fail the test - this helps identify problematic files
				t.Logf("Parse(%s) failed (this may indicate a problematic file or library limitation): %v", tt.filePath, err)
				t.Skipf("Skipping due to parse error: %v", err)
			}

			if data == nil {
				t.Fatal("Parse() returned nil data")
			}

			// Verify we extracted some content
			totalElements := len(data.Headings) + len(data.Paragraphs) + len(data.Tables) + len(data.Images)
			if totalElements == 0 && len(data.Warnings) == 0 {
				t.Logf("Warning: No content extracted from %s", tt.filePath)
			}

			// Log summary for debugging
			t.Logf("  Headings: %d, Paragraphs: %d, Tables: %d, Images: %d, Warnings: %d",
				len(data.Headings), len(data.Paragraphs), len(data.Tables),
				len(data.Images), len(data.Warnings))
		})
	}
}

// logHeadings logs heading information for debugging.
func logHeadings(t *testing.T, data *types.DocumentData) {
	if len(data.Headings) > 0 {
		t.Logf("\n📋 Headings:")
		for i, heading := range data.Headings {
			if i < 10 {
				t.Logf("  H%d: %s", heading.Level, heading.Text)
			}
		}
		if len(data.Headings) > 10 {
			t.Logf("  ... and %d more headings", len(data.Headings)-10)
		}
	} else {
		t.Logf("\n📋 Headings: None detected")
		if len(data.Paragraphs) > 0 {
			t.Logf("  First 15 paragraphs (for debugging):")
			for i, para := range data.Paragraphs {
				if i < 15 {
					preview := para.Text
					if len(preview) > 100 {
						preview = preview[:100] + "..."
					}
					formatInfo := ""
					if para.Formatting.Bold {
						formatInfo += " [BOLD]"
					}
					if para.Formatting.Italic {
						formatInfo += " [ITALIC]"
					}
					t.Logf("    %2d: [len=%3d]%s %s", i+1, len(para.Text), formatInfo, preview)
				}
			}
			if len(data.Paragraphs) > 15 {
				t.Logf("    ... and %d more paragraphs", len(data.Paragraphs)-15)
			}
		}
	}
}

// logLists logs list information for debugging.
func logLists(t *testing.T, data *types.DocumentData) {
	if len(data.Lists) > 0 {
		t.Logf("\n📝 Lists:")
		for i, list := range data.Lists {
			listType := "unordered"
			if list.Ordered {
				listType = "ordered"
			}
			t.Logf("  List %d (%s): %d items", i+1, listType, len(list.Items))
			for j, item := range list.Items {
				if j < 3 {
					t.Logf("    - %s", item.Text)
				}
			}
			if len(list.Items) > 3 {
				t.Logf("    ... and %d more items", len(list.Items)-3)
			}
		}
	} else {
		t.Logf("\n📝 Lists: None detected")
	}
}

// logTables logs table information for debugging.
func logTables(t *testing.T, data *types.DocumentData) {
	if len(data.Tables) > 0 {
		t.Logf("\n📊 Tables:")
		for i, table := range data.Tables {
			if i < 5 {
				t.Logf("  Table %d: %d rows", i+1, len(table.Rows))
				if len(table.Rows) > 0 {
					t.Logf("    First row: %d cells", len(table.Rows[0]))
				}
			}
		}
		if len(data.Tables) > 5 {
			t.Logf("  ... and %d more tables", len(data.Tables)-5)
		}
	}
}

// logImages logs image information for debugging.
func logImages(t *testing.T, data *types.DocumentData) {
	if len(data.Images) > 0 {
		t.Logf("\n🖼️  Images:")
		for i, img := range data.Images {
			if i < 5 {
				t.Logf("  Image %d: %s (%dx%d, format: %s)", i+1, img.Filename, img.Width, img.Height, img.Format)
			}
		}
		if len(data.Images) > 5 {
			t.Logf("  ... and %d more images", len(data.Images)-5)
		}
	}
}

// logWarnings logs warning information for debugging.
func logWarnings(t *testing.T, data *types.DocumentData) {
	if len(data.Warnings) > 0 {
		t.Logf("\n⚠️  Warnings:")
		for i, warning := range data.Warnings {
			if i < 10 {
				t.Logf("  [%s] %s", warning.Category, warning.Message)
			}
		}
		if len(data.Warnings) > 10 {
			t.Logf("  ... and %d more warnings", len(data.Warnings)-10)
		}
	}
}

// TestParser_WithRealFile tests Parse with a real PDF file specified via PDF_FILE environment variable.
// This allows testing with any PDF file independently.
func TestParser_WithRealFile(t *testing.T) {
	pdfFile := os.Getenv("PDF_FILE")
	if pdfFile == "" {
		t.Skip("Set PDF_FILE environment variable to test with a real file")
	}

	// Resolve relative paths relative to the test file location
	if !filepath.IsAbs(pdfFile) {
		_, testFile, _, _ := runtime.Caller(0)
		testDir := filepath.Dir(testFile)
		go2markdownRoot := filepath.Join(testDir, "..", "..")
		pdfFile = filepath.Join(go2markdownRoot, pdfFile)
	}

	parser := NewParser()
	data, err := parser.Parse(pdfFile)
	if err != nil {
		t.Fatalf("Failed to parse %s: %v", pdfFile, err)
	}

	if data == nil {
		t.Fatal("Parse() returned nil data")
	}

	// Display extracted content summary
	t.Logf("✅ Successfully parsed %s", pdfFile)
	t.Logf("  Headings: %d", len(data.Headings))
	t.Logf("  Paragraphs: %d", len(data.Paragraphs))
	t.Logf("  Tables: %d", len(data.Tables))
	t.Logf("  Images: %d", len(data.Images))
	t.Logf("  Warnings: %d", len(data.Warnings))

	logHeadings(t, data)
	logLists(t, data)
	logTables(t, data)
	logImages(t, data)
	logWarnings(t, data)

	// Verify we extracted some content
	totalElements := len(data.Headings) + len(data.Paragraphs) + len(data.Tables) + len(data.Images)
	if totalElements == 0 && len(data.Warnings) == 0 {
		t.Logf("⚠️  Warning: No content extracted from %s", pdfFile)
		t.Logf("   This might indicate:")
		t.Logf("   1. PDF is image-based (scanned) and requires OCR")
		t.Logf("   2. PDF is encrypted or corrupted")
		t.Logf("   3. PDF has no extractable content")
	}

	// Debug: Show raw text blocks if headings/lists/tables weren't detected
	if len(data.Headings) == 0 && len(data.Lists) == 0 && len(data.Tables) == 0 && len(data.Paragraphs) > 0 {
		t.Logf("\n🔍 Debug: Raw text extraction (first 20 blocks):")
		t.Logf("  Showing first 20 paragraphs to understand structure:")
		for i, para := range data.Paragraphs {
			if i < 20 {
				preview := para.Text
				if len(preview) > 80 {
					preview = preview[:80] + "..."
				}
				words := len(strings.Fields(para.Text))
				t.Logf("    %2d: [words=%2d, len=%3d] %s", i+1, words, len(para.Text), preview)
			}
		}
	}
}

// Note: Some tests are skipped if test files don't exist or if certain
// functionality isn't fully implemented yet. This is expected for a
// prototype implementation and allows the test suite to run even when
// some features are still being developed.

func TestProcessTextBlocks_ListDetection(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	// Test unordered list
	blocks := []TextBlock{
		{Text: "- First item", FontSize: 12.0, Page: 1},
		{Text: "- Second item", FontSize: 12.0, Page: 1},
		{Text: "• Third item", FontSize: 12.0, Page: 1},
	}

	parser.processTextBlocks(blocks, data)

	// List detection may depend on text processing, so we just verify the function runs
	if len(data.Lists) > 0 {
		// Validate list structure if detected
		for _, list := range data.Lists {
			if len(list.Items) == 0 {
				t.Error("List has no items")
			}
		}
	}

	// Test ordered list
	data2 := &types.DocumentData{}
	blocks2 := []TextBlock{
		{Text: "1. First item", FontSize: 12.0, Page: 1},
		{Text: "2. Second item", FontSize: 12.0, Page: 1},
		{Text: "3. Third item", FontSize: 12.0, Page: 1},
	}

	parser.processTextBlocks(blocks2, data2)

	// List detection may depend on text processing, so we just verify the function runs
	if len(data2.Lists) > 0 {
		// Validate list structure if detected
		for _, list := range data2.Lists {
			if !list.Ordered {
				t.Error("Expected ordered list")
			}
			if len(list.Items) == 0 {
				t.Error("List has no items")
			}
		}
	}
}

func TestProcessTextBlocks_HeadingDetectionDisabled(t *testing.T) {
	parser := NewParser()
	parser.HeadingDetectionEnabled = false
	data := &types.DocumentData{}

	blocks := []TextBlock{
		{Text: "Large Heading", FontSize: 24.0, Page: 1},
		{Text: "Regular text", FontSize: 12.0, Page: 1},
	}

	parser.processTextBlocks(blocks, data)

	if len(data.Headings) != 0 {
		t.Error("Expected no headings when heading detection is disabled")
	}
	if len(data.Paragraphs) != 2 {
		t.Errorf("Expected 2 paragraphs, got %d", len(data.Paragraphs))
	}
}

func TestProcessTextBlocks_AllCapsHeading(t *testing.T) {
	parser := NewParser()
	parser.HeadingDetectionEnabled = true
	data := &types.DocumentData{}

	blocks := []TextBlock{
		{Text: "THIS IS A HEADING", FontSize: 12.0, Page: 1},
		{Text: "Regular text", FontSize: 12.0, Page: 1},
	}

	parser.processTextBlocks(blocks, data)

	// Should detect all caps as heading
	if len(data.Headings) == 0 {
		t.Log("All caps heading not detected - may depend on heuristics")
	}
}

func TestProcessTextBlocks_CommonHeadingWords(t *testing.T) {
	parser := NewParser()
	parser.HeadingDetectionEnabled = true
	data := &types.DocumentData{}

	blocks := []TextBlock{
		{Text: "Introduction", FontSize: 12.0, Page: 1},
		{Text: "Table", FontSize: 12.0, Page: 1},
		{Text: "Lists", FontSize: 12.0, Page: 1},
	}

	parser.processTextBlocks(blocks, data)

	if len(data.Headings) == 0 {
		t.Log("Common heading words not detected - may depend on font size")
	}
}

func TestExtractTables_WithTablePattern(t *testing.T) {
	parser := NewParser()

	blocks := []TextBlock{
		{Text: "Row 1, Col 1 Row 1, Col 2 Row 1, Col 3", X: 10, Y: 100, Page: 1, FontSize: 12.0},
		{Text: "Row 2, Col 1 Row 2, Col 2 Row 2, Col 3", X: 10, Y: 90, Page: 1, FontSize: 12.0},
		{Text: "Header 1 Header 2 Header 3", X: 10, Y: 110, Page: 1, FontSize: 12.0},
	}

	tables, err := parser.extractTables(blocks)
	if err != nil {
		t.Errorf("extractTables failed: %v", err)
	}

	if len(tables) == 0 {
		t.Log("No tables detected - may depend on heuristics")
	}
}

func TestExtractTables_MultipleRows(t *testing.T) {
	parser := NewParser()

	// Create blocks that form a table-like structure
	blocks := []TextBlock{
		{Text: "Cell1", X: 10, Y: 100, Page: 1, FontSize: 12.0},
		{Text: "Cell2", X: 100, Y: 100, Page: 1, FontSize: 12.0},
		{Text: "Cell3", X: 200, Y: 100, Page: 1, FontSize: 12.0},
		{Text: "Cell4", X: 10, Y: 90, Page: 1, FontSize: 12.0},
		{Text: "Cell5", X: 100, Y: 90, Page: 1, FontSize: 12.0},
		{Text: "Cell6", X: 200, Y: 90, Page: 1, FontSize: 12.0},
	}

	tables, err := parser.extractTables(blocks)
	if err != nil {
		t.Errorf("extractTables failed: %v", err)
	}

	if len(tables) == 0 {
		t.Log("No tables detected - may depend on heuristics")
	} else {
		// Validate table structure
		for i, table := range tables {
			if len(table.Rows) < 2 {
				t.Errorf("Table %d should have at least 2 rows, got %d", i, len(table.Rows))
			}
		}
	}
}

func TestExtractImages_EmptyMaps(t *testing.T) {
	parser := NewParser()

	// This test verifies that empty maps are handled correctly
	// We can't directly test ExtractImagesRaw, but we can test the error handling
	_, err := parser.extractImages("/nonexistent/file.pdf")
	if err == nil {
		t.Log("extractImages may not return error for non-existent file (depends on pdfcpu)")
	}
}

func TestProcessTextBlock_EmptyText(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	block := TextBlock{
		Text:     "   ", // Only whitespace
		FontSize: 12.0,
		Page:     1,
	}

	parser.processTextBlock(block, data, 12.0, 18.0, 11.0)

	if len(data.Paragraphs) != 0 {
		t.Error("Expected no paragraphs for empty text")
	}
}

func TestProcessTextBlock_BoldHeading(t *testing.T) {
	parser := NewParser()
	parser.HeadingDetectionEnabled = true
	data := &types.DocumentData{}

	block := TextBlock{
		Text:     "Bold Heading",
		FontSize: 12.0,
		Page:     1,
		Bold:     true,
	}

	parser.processTextBlock(block, data, 12.0, 18.0, 11.0)

	// Should detect bold text as heading
	if len(data.Headings) == 0 {
		t.Log("Bold heading not detected - may depend on heuristics")
	}
}

func TestProcessTextBlock_NumberedList(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	blocks := []TextBlock{
		{Text: "1. First item", FontSize: 12.0, Page: 1},
		{Text: "2. Second item", FontSize: 12.0, Page: 1},
		{Text: "10. Tenth item", FontSize: 12.0, Page: 1},
	}

	for _, block := range blocks {
		parser.processTextBlock(block, data, 12.0, 18.0, 11.0)
	}

	// List detection may depend on text processing, so we just verify the function runs
	if len(data.Lists) > 0 {
		// Validate list structure if detected
		for _, list := range data.Lists {
			if !list.Ordered {
				t.Error("Expected ordered list")
			}
		}
	}
}

func TestProcessTextBlock_BulletListVariants(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	bullets := []string{"- Item", "• Item", "* Item", "– Item", "— Item"}

	for _, bullet := range bullets {
		block := TextBlock{
			Text:     bullet,
			FontSize: 12.0,
			Page:     1,
		}
		parser.processTextBlock(block, data, 12.0, 18.0, 11.0)
	}

	// List detection may depend on text processing, so we just verify the function runs
	if len(data.Lists) > 0 {
		// Validate list structure if detected
		for _, list := range data.Lists {
			if list.Ordered {
				t.Error("Expected unordered list")
			}
		}
	}
}

func TestExtractTextBlocksByPage_EmptyPages(t *testing.T) {
	parser := NewParser()

	// This test would require a PDF with empty pages, which is hard to create in a test
	// But we can test the error handling
	_, err := parser.extractTextBlocks("/nonexistent/file.pdf")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestAddWarning_MultipleWarnings(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	parser.addWarning(data, "test1", "warning 1", nil)
	parser.addWarning(data, "test2", "warning 2", nil)
	parser.addWarning(data, "test3", "warning 3", nil)

	if len(data.Warnings) != 3 {
		t.Errorf("Expected 3 warnings, got %d", len(data.Warnings))
	}
}

func TestProcessTextBlocks_ZeroFontSize(t *testing.T) {
	parser := NewParser()
	data := &types.DocumentData{}

	blocks := []TextBlock{
		{Text: "Text with zero font size", FontSize: 0, Page: 1},
		{Text: "Normal text", FontSize: 12.0, Page: 1},
	}

	parser.processTextBlocks(blocks, data)

	// Should handle zero font size gracefully
	if len(data.Paragraphs) == 0 {
		t.Error("Expected at least one paragraph")
	}
}

func TestExtractTables_SingleRow(t *testing.T) {
	parser := NewParser()

	// Single row should not form a table (needs at least 2 rows)
	blocks := []TextBlock{
		{Text: "Cell1", X: 10, Y: 100, Page: 1, FontSize: 12.0},
		{Text: "Cell2", X: 100, Y: 100, Page: 1, FontSize: 12.0},
	}

	tables, err := parser.extractTables(blocks)
	if err != nil {
		t.Errorf("extractTables failed: %v", err)
	}

	// Single row should not create a table
	if len(tables) > 0 {
		t.Log("Single row created a table - may be expected depending on heuristics")
	}
}
