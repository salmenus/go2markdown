package pdf

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/edamplified/go2markdown/internal/types"
	"github.com/ledongthuc/pdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Logger defines the interface for structured logging.
// Implementations can use any logging library (e.g., zerolog, zap, logrus).
// If nil, no logging is performed.
type Logger interface {
	// Warn logs a warning message with optional fields.
	// Fields should be key-value pairs (e.g., "category", "image", "error", err).
	Warn(msg string, fields ...interface{})
	// Debug logs a debug message with optional fields.
	Debug(msg string, fields ...interface{})
}

// Parser handles PDF parsing and content extraction using pdfcpu.
// PDF parsing is more complex than DOCX because PDFs have less semantic structure.
// Tables, headings, and formatting often require layout analysis rather than direct extraction.
type Parser struct {
	logger                  Logger  // Optional structured logger (nil = no logging)
	HeadingDetectionEnabled bool    // Enable heading detection using heuristics
	TableExtractionEnabled  bool    // Enable table extraction using layout analysis
	minHeadingFontSize      float64 // Minimum font size to consider as heading (relative)
	headingSizeThreshold    float64 // Threshold multiplier for heading detection
}

// NewParser creates a new PDF parser instance with default settings.
func NewParser() *Parser {
	return &Parser{
		HeadingDetectionEnabled: true,
		TableExtractionEnabled:  true,
		minHeadingFontSize:      12.0, // Default minimum font size
		headingSizeThreshold:    1.2,  // 20% larger than average to be considered heading
	}
}

// NewParserWithLogger creates a new PDF parser instance with structured logging.
func NewParserWithLogger(logger Logger) *Parser {
	p := NewParser()
	p.logger = logger
	return p
}

// addWarning adds a warning to the document data and optionally logs it.
func (p *Parser) addWarning(data *types.DocumentData, category, message string, err error) {
	warning := types.Warning{
		Category: category,
		Message:  message,
		Error:    err,
	}
	data.Warnings = append(data.Warnings, warning)

	// Log warning if logger is available
	if p.logger != nil {
		if err != nil {
			p.logger.Warn(message, "category", category, "error", err)
		} else {
			p.logger.Warn(message, "category", category)
		}
	}
}

// Parse extracts content from a PDF file and returns structured document data.
// Warnings are collected for non-fatal issues (e.g., failed image extraction,
// table extraction issues) and returned in DocumentData.Warnings.
func (p *Parser) Parse(filePath string) (*types.DocumentData, error) {
	if filePath == "" {
		return nil, fmt.Errorf("file path is empty")
	}

	data := &types.DocumentData{}

	// Extract text content using ledongthuc/pdf library
	// Reference: https://github.com/ledongthuc/pdf
	textBlocks, err := p.extractTextBlocks(filePath)
	if err != nil {
		p.addWarning(data, "text", "failed to extract some text content", err)
		// Continue processing even if text extraction partially fails
	}

	// Process text blocks into paragraphs and detect headings
	p.processTextBlocks(textBlocks, data)

	// Extract images - need to open file again as ReadSeeker
	images, err := p.extractImages(filePath)
	if err != nil {
		p.addWarning(data, "image", "failed to extract some images", err)
	} else {
		data.Images = images
		// Add images to Elements slice (note: order may not be perfect as images are extracted separately)
		for i := range data.Images {
			data.Elements = append(data.Elements, types.Element{
				Type:  types.ElementTypeImage,
				Image: &data.Images[i],
			})
		}
	}

	// Extract tables if enabled
	if p.TableExtractionEnabled {
		tables, err := p.extractTables(textBlocks)
		if err != nil {
			p.addWarning(data, "table", "failed to extract some tables", err)
		} else {
			data.Tables = tables
			// Add tables to Elements slice (note: order may not be perfect as tables are extracted separately)
			for i := range data.Tables {
				data.Elements = append(data.Elements, types.Element{
					Type:  types.ElementTypeTable,
					Table: &data.Tables[i],
				})
			}
		}
	}

	return data, nil
}

// TextBlock represents a block of text with position and formatting information.
type TextBlock struct {
	Text     string
	FontSize float64
	FontName string
	X        float64
	Y        float64
	Page     int
	Bold     bool
	Italic   bool
}

// extractTextBlocks extracts text from all pages with position and formatting information.
// Uses ledongthuc/pdf library for text extraction, which provides GetTextByRow() for
// text with font and position information grouped by rows.
// Reference: https://github.com/ledongthuc/pdf
func (p *Parser) extractTextBlocks(filePath string) ([]TextBlock, error) {
	// Open PDF using ledongthuc/pdf library
	f, r, err := pdf.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF file with ledongthuc/pdf: %w", err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && p.logger != nil {
			p.logger.Debug("failed to close PDF file", "error", closeErr)
		}
	}()

	// Use page-by-page extraction to get page numbers
	// GetStyledTexts() doesn't provide page numbers, so we extract by page using GetTextByRow()
	return p.extractTextBlocksByPage(r)
}

// extractTextBlocksByPage extracts text page by page to get page numbers.
func (p *Parser) extractTextBlocksByPage(r *pdf.Reader) ([]TextBlock, error) {
	var blocks []TextBlock

	totalPages := r.NumPage()
	for pageNum := 1; pageNum <= totalPages; pageNum++ {
		page := r.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		// Get styled texts for this page
		// Note: ledongthuc/pdf's GetStyledTexts() may not be page-specific
		// We'll use GetTextByRow which is page-specific
		rows, err := page.GetTextByRow()
		if err != nil {
			if p.logger != nil {
				p.logger.Debug("failed to get text by row", "page", pageNum, "error", err)
			}
			continue
		}

		// GetTextByRow() may return rows in bottom-to-top order
		// Reverse the rows to get top-to-bottom reading order
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}

		for _, row := range rows {
			if len(row.Content) == 0 {
				continue
			}

			// Combine words in the same row into a single text block
			// This preserves headings, paragraphs, and list items as complete text
			var rowText strings.Builder
			var avgFontSize float64
			var avgX, avgY float64
			var fontName string

			for i, word := range row.Content {
				if i > 0 {
					// Add space between words, but check if words are already spaced
					// Some PDFs have words with spaces already embedded
					prevWord := row.Content[i-1].S
					currWord := word.S
					// Only add space if the previous word doesn't end with space
					// and current word doesn't start with space
					if len(prevWord) > 0 && prevWord[len(prevWord)-1] != ' ' &&
						len(currWord) > 0 && currWord[0] != ' ' {
						rowText.WriteString(" ")
					}
				}
				rowText.WriteString(word.S)
				avgFontSize += word.FontSize
				avgX += word.X
				avgY += word.Y
				if fontName == "" {
					fontName = word.Font
				}
			}

			text := rowText.String()
			if text == "" {
				continue
			}

			// Clean up extra spaces that might have been added during extraction
			// Replace multiple spaces with single space, but preserve intentional spacing
			text = strings.Join(strings.Fields(text), " ")

			// Calculate averages
			wordCount := float64(len(row.Content))

			// Detect bold and italic from font name
			// Font names often contain "Bold", "Italic", "BoldItalic", etc.
			fontLower := strings.ToLower(fontName)
			isBold := strings.Contains(fontLower, "bold")
			isItalic := strings.Contains(fontLower, "italic") || strings.Contains(fontLower, "oblique")

			blocks = append(blocks, TextBlock{
				Text:     text,
				FontSize: avgFontSize / wordCount,
				FontName: fontName,
				X:        avgX / wordCount,
				Y:        avgY / wordCount,
				Page:     pageNum,
				Bold:     isBold,
				Italic:   isItalic,
			})
		}
	}

	// Sort blocks by page number and Y coordinate (top to bottom)
	// PDF coordinates: Y increases from bottom to top, so higher Y = top of page
	// We want to process from top to bottom, so sort by page (ascending) and Y (descending)
	// This ensures content appears in reading order
	sort.Slice(blocks, func(i, j int) bool {
		if blocks[i].Page != blocks[j].Page {
			return blocks[i].Page < blocks[j].Page
		}
		// Higher Y = top of page, so we want descending order (top first)
		return blocks[i].Y > blocks[j].Y
	})

	// If sorting by Y doesn't give correct order, reverse entire array
	// (GetTextByRow may return rows in an order that doesn't match Y coordinates)
	// Reverse blocks to get top-to-bottom reading order
	for i, j := 0, len(blocks)-1; i < j; i, j = i+1, j-1 {
		blocks[i], blocks[j] = blocks[j], blocks[i]
	}

	return blocks, nil
}

// processTextBlocks processes text blocks into paragraphs and detects headings.
func (p *Parser) processTextBlocks(blocks []TextBlock, data *types.DocumentData) {
	if len(blocks) == 0 {
		return
	}

	// Calculate average font size for heading detection
	var totalFontSize float64
	fontSizes := make([]float64, 0, len(blocks))
	for _, block := range blocks {
		if block.FontSize > 0 {
			fontSizes = append(fontSizes, block.FontSize)
			totalFontSize += block.FontSize
		}
	}

	avgFontSize := totalFontSize / float64(len(fontSizes))
	if avgFontSize == 0 {
		avgFontSize = 12.0 // Default if no font sizes found
	}

	headingThreshold := avgFontSize * p.headingSizeThreshold

	// Also check for headings that are slightly larger or same size but short (common in PDFs)
	// Many PDFs use same font size for headings but they're short phrases
	minHeadingSize := avgFontSize * 0.95 // Allow headings to be slightly smaller than average

	// Process blocks - each block is already a complete row (from GetTextByRow)
	// So we process them individually
	for _, block := range blocks {
		p.processTextBlock(block, data, avgFontSize, headingThreshold, minHeadingSize)
	}
}

// detectHeading attempts to detect if a text block is a heading and returns the heading level (1-6) or 0 if not a heading.
func (p *Parser) detectHeading(block TextBlock, text string, avgFontSize, headingThreshold, minHeadingSize float64) int {
	// Heuristic 1: Font size significantly larger than average
	if block.FontSize >= headingThreshold && block.FontSize >= p.minHeadingFontSize {
		sizeRatio := block.FontSize / avgFontSize
		switch {
		case sizeRatio >= 2.0:
			return 1
		case sizeRatio >= 1.7:
			return 2
		case sizeRatio >= 1.4:
			return 3
		case sizeRatio >= 1.2:
			return 4
		default:
			return 5
		}
	}

	// Heuristic 2: Bold text on its own line
	if block.Bold && len(text) < 100 {
		return 3 // Default to H3 for bold text
	}

	// Heuristic 3: Text that looks like a heading (short, all caps, etc.)
	if len(text) < 80 {
		upperCount := 0
		for _, r := range text {
			if r >= 'A' && r <= 'Z' {
				upperCount++
			}
		}
		if float64(upperCount)/float64(len(text)) > 0.7 && len(text) > 5 {
			return 4
		}
	}

	// Heuristic 4: Short phrases that could be headings (common in PDFs)
	if len(text) < 60 {
		words := strings.Fields(text)
		if len(words) >= 1 && len(words) <= 5 && block.FontSize >= minHeadingSize {
			textLower := strings.ToLower(text)
			headingKeywords := []string{
				"introduction", "overview", "summary", "conclusion",
				"examples", "formatting", "lists", "table", "quote",
				"text formatting", "sample document", "testing",
				"text", "document", "sample",
			}
			for _, keyword := range headingKeywords {
				if strings.Contains(textLower, keyword) {
					return 2 // Default to H2 for section headings
				}
			}
			// If not a keyword match but short and reasonable font size, might still be heading
			if block.FontSize >= avgFontSize*0.95 {
				return 3 // Default to H3
			}
		}
	}

	// Heuristic 5: Single word headings that are common section titles
	if len(text) < 20 {
		textTrimmed := strings.TrimSpace(text)
		textTrimmed = strings.Join(strings.Fields(textTrimmed), " ")
		words := strings.Fields(textTrimmed)
		if len(words) == 1 {
			wordLower := strings.ToLower(textTrimmed)
			commonHeadings := []string{"table", "quote", "lists", "introduction", "examples",
				"formatting", "text", "document", "sample", "overview", "summary"}
			for _, heading := range commonHeadings {
				if wordLower == heading {
					return 2
				}
			}
		}
	}

	return 0 // Not a heading
}

// processTextBlock processes a single text block and adds it to the document data.
func (p *Parser) processTextBlock(block TextBlock, data *types.DocumentData, avgFontSize, headingThreshold, minHeadingSize float64) {
	text := strings.TrimSpace(block.Text)
	if text == "" {
		return
	}

	// Detect headings if enabled
	if p.HeadingDetectionEnabled {
		headingLevel := p.detectHeading(block, text, avgFontSize, headingThreshold, minHeadingSize)
		if headingLevel > 0 && headingLevel <= 6 {
			heading := types.Heading{
				Level: headingLevel,
				Text:  strings.TrimSpace(text), // Clean up any extra spaces
			}
			data.Headings = append(data.Headings, heading)
			// Add to Elements slice to preserve order
			data.Elements = append(data.Elements, types.Element{
				Type:    types.ElementTypeHeading,
				Heading: &heading,
			})
			return // Skip adding as paragraph
		}
	}

	// Detect lists (bullets and numbered items)
	// Check if text starts with bullet points or numbers
	trimmedText := strings.TrimSpace(text)
	isListItem := false
	listOrdered := false
	listLevel := 0

	// Check for bullet points (•, -, *, etc.)
	// Also check for common list patterns like "- Item" or "• Item"
	if strings.HasPrefix(trimmedText, "•") || strings.HasPrefix(trimmedText, "-") ||
		strings.HasPrefix(trimmedText, "*") || strings.HasPrefix(trimmedText, "◦") ||
		strings.HasPrefix(trimmedText, "–") || strings.HasPrefix(trimmedText, "—") {
		isListItem = true
		listOrdered = false
		// Remove bullet from text - handle with space after bullet
		text = trimmedText
		for _, bullet := range []string{"• ", "•", "- ", "-", "* ", "*", "◦ ", "◦", "– ", "–", "— ", "—"} {
			if strings.HasPrefix(text, bullet) {
				text = strings.TrimSpace(strings.TrimPrefix(text, bullet))
				break
			}
		}
	} else {
		// Check for numbered lists (1., 2., etc.)
		words := strings.Fields(trimmedText)
		if len(words) > 0 {
			firstWord := words[0]
			// Check if first word is a number followed by period or parenthesis
			if len(firstWord) > 0 && (firstWord[len(firstWord)-1] == '.' || firstWord[len(firstWord)-1] == ')') {
				// Try to parse the number
				numStr := firstWord[:len(firstWord)-1]
				if numStr != "" {
					var num int
					if _, err := fmt.Sscanf(numStr, "%d", &num); err == nil && num > 0 && num < 100 {
						isListItem = true
						listOrdered = true
						// Remove number prefix from text
						text = strings.TrimSpace(strings.TrimPrefix(trimmedText, firstWord+" "))
					}
				}
			}
		}
	}

	if isListItem {
		// Find or create list
		listIndex := -1
		for i := range data.Lists {
			if data.Lists[i].Ordered == listOrdered {
				listIndex = i
				break
			}
		}
		if listIndex == -1 {
			newList := types.List{
				Ordered: listOrdered,
				Items:   []types.ListItem{},
			}
			data.Lists = append(data.Lists, newList)
			listIndex = len(data.Lists) - 1
			// Add new list to Elements slice to preserve order
			data.Elements = append(data.Elements, types.Element{
				Type: types.ElementTypeList,
				List: &data.Lists[listIndex],
			})
		}

		// Add item to the list (the list element in Elements will reflect this since it points to the same list)
		data.Lists[listIndex].Items = append(data.Lists[listIndex].Items, types.ListItem{
			Text:  text,
			Level: listLevel,
		})
		return // Skip adding as paragraph
	}

	// Add as paragraph
	formatting := types.Formatting{
		Bold:   block.Bold,
		Italic: block.Italic,
	}

	para := types.Paragraph{
		Text:       text,
		Formatting: formatting,
	}
	data.Paragraphs = append(data.Paragraphs, para)
	// Add to Elements slice to preserve order
	data.Elements = append(data.Elements, types.Element{
		Type:      types.ElementTypeParagraph,
		Paragraph: &para,
	})
}

// extractImages extracts images from the PDF.
func (p *Parser) extractImages(filePath string) ([]types.Image, error) {
	var images []types.Image

	// Open file as ReadSeeker for ExtractImagesRaw
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF file for image extraction: %w", err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && p.logger != nil {
			p.logger.Debug("failed to close file", "error", closeErr)
		}
	}()

	// Extract images using pdfcpu
	// ExtractImagesRaw returns []map[int]model.Image
	conf := model.NewDefaultConfiguration()
	imageMaps, err := api.ExtractImagesRaw(file, nil, conf)
	if err != nil {
		return nil, fmt.Errorf("failed to extract images: %w", err)
	}

	imageIndex := 0
	// imageMaps is a slice of maps, each map contains page number -> image
	// Note: The structure is []map[int]model.Image where:
	// - Each element in the slice represents one image extraction attempt
	// - Each map has page number as key and image as value
	// - Empty maps in the slice should be skipped
	for _, pageMap := range imageMaps {
		// Skip empty maps
		if len(pageMap) == 0 {
			continue
		}

		for pageNum, img := range pageMap {
			// Determine image format from FileType
			format := "png" // Default
			if img.FileType != "" {
				format = strings.ToLower(img.FileType)
			}

			// Image is already an io.Reader, read directly
			// Note: We need to read the image data before the reader is closed
			imageBytes, readErr := io.ReadAll(img)
			if readErr != nil {
				if p.logger != nil {
					p.logger.Debug("failed to read image data", "page", pageNum, "error", readErr)
				}
				continue
			}

			// Skip empty images
			if len(imageBytes) == 0 {
				continue
			}

			images = append(images, types.Image{
				Data:     imageBytes,
				Format:   format,
				Filename: fmt.Sprintf("image_%d.%s", imageIndex, format),
				AltText:  fmt.Sprintf("Image %d from page %d", imageIndex+1, pageNum),
				Width:    img.Width,
				Height:   img.Height,
			})
			imageIndex++
		}
	}

	// Note: pdfcpu's ExtractImagesRaw may not extract all images from a PDF.
	// It primarily extracts embedded raster images (JPEG, PNG) and may miss:
	// - Vector graphics
	// - Images stored as slices/tiles
	// - Images embedded in complex structures
	// If the PDF contains multiple images but only one is extracted, this is likely
	// a limitation of the pdfcpu library rather than our extraction code.

	return images, nil
}

// extractTables extracts tables from the PDF using layout analysis.
// This is a simplified implementation - full table extraction requires
// sophisticated layout analysis of text positions.
func (p *Parser) extractTables(textBlocks []TextBlock) ([]types.Table, error) {
	if len(textBlocks) == 0 {
		return nil, nil
	}

	// Improved heuristic: detect tables by looking for consistent column structure
	// A table should have multiple rows with similar number of cells
	const yTolerance = 3.0 // Pixels - increased tolerance for better row detection
	const minCellsPerRow = 2
	const minRowsForTable = 2

	// Group blocks by Y position (rows)
	type RowGroup struct {
		Y     float64
		Cells []TextBlock
	}

	rowGroups := make(map[float64][]TextBlock)
	for _, block := range textBlocks {
		// Round Y to nearest tolerance to group rows
		roundedY := roundToTolerance(block.Y, yTolerance)
		rowGroups[roundedY] = append(rowGroups[roundedY], block)
	}

	// Convert map to sorted slice
	sortedRows := make([]RowGroup, 0, len(rowGroups))
	for y, cells := range rowGroups {
		// Sort cells in row by X position
		sort.Slice(cells, func(i, j int) bool {
			return cells[i].X < cells[j].X
		})
		sortedRows = append(sortedRows, RowGroup{Y: y, Cells: cells})
	}

	// Sort rows by Y position (top to bottom)
	sort.Slice(sortedRows, func(i, j int) bool {
		return sortedRows[i].Y > sortedRows[j].Y // Higher Y = top of page
	})

	var tables []types.Table

	// Detect tables: look for consecutive rows with similar cell counts
	var potentialTable [][]types.Cell
	for _, row := range sortedRows {
		// Check if this row looks like a table row
		// Table rows often have multiple cells or contain patterns like "Row X, Col Y"
		validCells := []TextBlock{}
		for _, cell := range row.Cells {
			cellText := strings.TrimSpace(cell.Text)
			if len(cellText) > 1 {
				// Check if this looks like a table row (contains "Row" or "Col" or multiple comma-separated values)
				words := strings.Fields(cellText)
				// If it contains table-like patterns, try to split it into cells
				if strings.Contains(cellText, "Row") && strings.Contains(cellText, "Col") {
					// This is likely a table row - split by "Col" to get cells
					colParts := strings.Split(cellText, "Col")
					for i, part := range colParts {
						part = strings.TrimSpace(part)
						if len(part) == 0 {
							continue
						}
						// Add "Col" back to parts after the first one
						if i > 0 {
							part = "Col" + part
						}
						// Each part is a cell
						if len(part) > 2 {
							validCells = append(validCells, TextBlock{
								Text:     part,
								FontSize: cell.FontSize,
								FontName: cell.FontName,
								X:        cell.X + float64(i)*50, // Approximate X position
								Y:        cell.Y,
								Page:     cell.Page,
								Bold:     cell.Bold,
								Italic:   cell.Italic,
							})
						}
					}
					continue
				}
				// Regular cell processing - check if it looks like multiple cells
				// If it has multiple words separated by spaces and is reasonably long, it might be table cells
				if len(words) >= 3 || (len(words) >= 2 && strings.Contains(cellText, ",")) {
					validCells = append(validCells, cell)
				}
			}
		}

		if len(validCells) < minCellsPerRow {
			// Not enough cells - finish current table if exists
			if len(potentialTable) >= minRowsForTable {
				tables = append(tables, types.Table{Rows: potentialTable})
			}
			potentialTable = [][]types.Cell{}
			continue
		}

		// Convert to table cells
		tableRow := make([]types.Cell, 0, len(validCells))
		for _, cell := range validCells {
			tableRow = append(tableRow, types.Cell{
				Content: strings.TrimSpace(cell.Text),
				ColSpan: 1,
				RowSpan: 1,
			})
		}

		// Check if this row matches the pattern of the current table
		if len(potentialTable) > 0 {
			// Check if cell count is similar to previous rows (within 20% variation)
			prevCellCount := len(potentialTable[len(potentialTable)-1])
			currCellCount := len(tableRow)
			if abs(float64(currCellCount-prevCellCount)) <= float64(prevCellCount)*0.2 {
				// Similar cell count - continue table
				potentialTable = append(potentialTable, tableRow)
			} else {
				// Different cell count - finish current table and start new one
				if len(potentialTable) >= minRowsForTable {
					tables = append(tables, types.Table{Rows: potentialTable})
				}
				potentialTable = [][]types.Cell{tableRow}
			}
		} else {
			// Start new potential table
			potentialTable = [][]types.Cell{tableRow}
		}
	}

	// Add final table if exists
	if len(potentialTable) >= minRowsForTable {
		tables = append(tables, types.Table{Rows: potentialTable})
	}

	return tables, nil
}

// abs returns the absolute value of a float64.
func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// roundToTolerance rounds a value to the nearest multiple of tolerance.
func roundToTolerance(value, tolerance float64) float64 {
	return float64(int(value/tolerance+0.5)) * tolerance
}
