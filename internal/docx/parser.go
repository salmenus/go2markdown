package docx

import (
	"fmt"
	"reflect"
	"strings"
	"unsafe"

	"github.com/edamplified/go2markdown/internal/types"
	"github.com/gomutex/godocx"
	"github.com/gomutex/godocx/docx"
	"github.com/gomutex/godocx/wml/ctypes"
	"github.com/gomutex/godocx/wml/stypes"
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

// Parser handles DOCX parsing and content extraction.
type Parser struct {
	logger Logger // Optional structured logger (nil = no logging)
}

// NewParser creates a new DOCX parser instance.
func NewParser() *Parser {
	return &Parser{}
}

// NewParserWithLogger creates a new DOCX parser instance with structured logging.
func NewParserWithLogger(logger Logger) *Parser {
	return &Parser{logger: logger}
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

// Parse extracts content from a DOCX file and returns structured document data.
// Warnings are collected for non-fatal issues (e.g., failed image extraction,
// table extraction issues) and returned in DocumentData.Warnings.
func (p *Parser) Parse(filePath string) (*types.DocumentData, error) {
	rootDoc, err := godocx.OpenDocument(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open DOCX file: %w", err)
	}

	data := &types.DocumentData{}

	// Ensure document is closed, adding warning if close fails
	defer func() {
		if closeErr := rootDoc.Close(); closeErr != nil {
			// Add warning about close failure
			p.addWarning(data, "close", "failed to close document", closeErr)
			// Also log if logger is available
			if p.logger != nil {
				p.logger.Warn("failed to close document", "error", closeErr)
			}
		}
	}()

	if rootDoc.Document == nil || rootDoc.Document.Body == nil {
		return nil, fmt.Errorf("document body is empty")
	}

	// Extract images from relationships first (needed to map by relationship ID)
	// Warnings are automatically added to data.Warnings by extractImages
	allImages, _ := p.extractImages(rootDoc, data)

	// Create a map of images by relationship ID for inline lookup
	imageMap := make(map[string]*types.Image)
	imageIndex := 0
	for _, rel := range rootDoc.Document.DocRels.Relationships {
		if rel != nil && strings.HasPrefix(rel.Type, "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image") {
			// Find matching image
			for i := range allImages {
				if allImages[i].Filename == rel.Target {
					imageMap[rel.ID] = &allImages[i]
					imageIndex++
					break
				}
			}
		}
	}
	data.Images = allImages

	// Extract content from document body in order
	for _, child := range rootDoc.Document.Body.Children {
		if child.Para != nil {
			// Extract paragraph content (may add heading, paragraph, list, link, or image to Elements)
			p.extractParagraphContent(child.Para, rootDoc, data, imageMap)
		} else if child.Table != nil {
			// Extract table content
			table := p.extractTable(child.Table, data)
			if table != nil {
				data.Tables = append(data.Tables, *table)
				// Add to Elements slice to preserve order
				data.Elements = append(data.Elements, types.Element{
					Type:  types.ElementTypeTable,
					Table: table,
				})
			}
		}
	}

	return data, nil
}

// extractParagraphContent extracts content from a paragraph, including headings, text, lists, links, and images.
func (p *Parser) extractParagraphContent(para *docx.Paragraph, rootDoc *docx.RootDoc, data *types.DocumentData, imageMap map[string]*types.Image) {
	ct := para.GetCT()
	if ct == nil {
		return
	}

	// Extract text and formatting from runs
	var textBuilder strings.Builder
	var formatting types.Formatting
	var links []types.Link
	var isList bool
	var listLevel int
	var listOrdered bool

	// Check if paragraph is a heading
	headingLevel := p.detectHeading(ct, rootDoc)
	if headingLevel > 0 {
		text := p.extractTextFromParagraph(ct)
		if text != "" {
			heading := types.Heading{
				Level: headingLevel,
				Text:  text,
			}
			data.Headings = append(data.Headings, heading)
			// Add to Elements slice to preserve order
			data.Elements = append(data.Elements, types.Element{
				Type:    types.ElementTypeHeading,
				Heading: &heading,
			})
		}
		return
	}

	// Check if paragraph is a list item
	if ct.Property != nil && ct.Property.NumProp != nil {
		isList = true
		if ct.Property.NumProp.ILvl != nil {
			listLevel = ct.Property.NumProp.ILvl.Val
		}
		// Determine if ordered or unordered (simplified - would need to check numbering definition)
		listOrdered = true // Default to ordered, could be improved
	}

	// Extract content from paragraph children
	for _, paraChild := range ct.Children {
		if paraChild.Run != nil {
			// Check for images in run (drawings)
			if img := p.extractImageFromRun(paraChild.Run, rootDoc, imageMap, data); img != nil {
				// Add image to Elements at current position
				data.Elements = append(data.Elements, types.Element{
					Type:  types.ElementTypeImage,
					Image: img,
				})
			}
			runText, runFormatting := p.extractTextFromRun(paraChild.Run)
			textBuilder.WriteString(runText)
			// Merge formatting (if any run has formatting, apply it)
			if runFormatting.Bold {
				formatting.Bold = true
			}
			if runFormatting.Italic {
				formatting.Italic = true
			}
			if runFormatting.Underline {
				formatting.Underline = true
			}
			if runFormatting.Code {
				formatting.Code = true
			}
		} else if paraChild.Link != nil {
			// Extract hyperlink
			linkText, linkURL := p.extractHyperlink(paraChild.Link, rootDoc)
			if linkText != "" && linkURL != "" {
				links = append(links, types.Link{
					Text: linkText,
					URL:  linkURL,
				})
				textBuilder.WriteString(linkText)
			}
		}
	}

	text := strings.TrimSpace(textBuilder.String())
	if text == "" {
		return
	}

	// Add as list item or paragraph
	if isList {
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
			// Add new list to Elements slice
			data.Elements = append(data.Elements, types.Element{
				Type: types.ElementTypeList,
				List: &data.Lists[listIndex],
			})
		}

		data.Lists[listIndex].Items = append(data.Lists[listIndex].Items, types.ListItem{
			Text:  text,
			Level: listLevel,
		})
	} else {
		// Add as regular paragraph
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

	// Add links
	for _, link := range links {
		data.Links = append(data.Links, link)
		// Add to Elements slice to preserve order
		data.Elements = append(data.Elements, types.Element{
			Type: types.ElementTypeLink,
			Link: &link,
		})
	}
}

// extractTextFromParagraph extracts all text from a paragraph.
func (p *Parser) extractTextFromParagraph(ct *ctypes.Paragraph) string {
	var builder strings.Builder
	for _, paraChild := range ct.Children {
		if paraChild.Run != nil {
			text, _ := p.extractTextFromRun(paraChild.Run)
			builder.WriteString(text)
		} else if paraChild.Link != nil {
			// For links, we'll extract text from the link's children
			for _, linkChild := range paraChild.Link.Children {
				if linkChild.Run != nil {
					text, _ := p.extractTextFromRun(linkChild.Run)
					builder.WriteString(text)
				}
			}
		}
	}
	return builder.String()
}

// extractTextFromRun extracts text and formatting from a run.
func (p *Parser) extractTextFromRun(run *ctypes.Run) (string, types.Formatting) {
	var builder strings.Builder
	formatting := types.Formatting{}

	// Extract formatting from run properties
	if run.Property != nil {
		if run.Property.Bold != nil && run.Property.Bold.Val != nil && *run.Property.Bold.Val == stypes.OnOffTrue {
			formatting.Bold = true
		}
		if run.Property.Italic != nil && run.Property.Italic.Val != nil && *run.Property.Italic.Val == stypes.OnOffTrue {
			formatting.Italic = true
		}
		if run.Property.Underline != nil && run.Property.Underline.Val != stypes.UnderlineNone {
			formatting.Underline = true
		}
		// Check for code/monospace (usually indicated by font family)
		if run.Property.Fonts != nil {
			if strings.Contains(strings.ToLower(run.Property.Fonts.Ascii), "mono") {
				formatting.Code = true
			}
		}
	}

	// Extract text from run children
	for _, runChild := range run.Children {
		switch {
		case runChild.Text != nil:
			builder.WriteString(runChild.Text.Text)
		case runChild.Break != nil:
			builder.WriteString("\n")
		case runChild.Tab != nil:
			builder.WriteString("\t")
		}
	}

	return builder.String(), formatting
}

// extractImageFromRun checks if a run contains an image (drawing) and returns it.
func (p *Parser) extractImageFromRun(run *ctypes.Run, rootDoc *docx.RootDoc, imageMap map[string]*types.Image, data *types.DocumentData) *types.Image {
	// Check run children for drawings (images)
	// In DOCX, images are embedded as Drawing elements in runs
	for _, runChild := range run.Children {
		// Check if run child has a drawing (image)
		// The godocx library may represent this differently - check available fields
		if runChild.Drawing != nil {
			// Try to extract relationship ID from drawing
			// For now, use first unused image from map
			for relID, img := range imageMap {
				// Mark as used by removing from map
				delete(imageMap, relID)
				return img
			}
		}
	}
	return nil
}

// extractHyperlink extracts text and URL from a hyperlink.
func (p *Parser) extractHyperlink(link *ctypes.Hyperlink, rootDoc *docx.RootDoc) (string, string) {
	var textBuilder strings.Builder

	// Extract text from link children
	for _, linkChild := range link.Children {
		if linkChild.Run != nil {
			text, _ := p.extractTextFromRun(linkChild.Run)
			textBuilder.WriteString(text)
		}
	}

	text := strings.TrimSpace(textBuilder.String())

	// Extract URL from relationship
	url := ""
	if link.ID != "" {
		for _, rel := range rootDoc.Document.DocRels.Relationships {
			if rel != nil && rel.ID == link.ID {
				url = rel.Target
				break
			}
		}
	}

	return text, url
}

// detectHeading detects if a paragraph is a heading and returns its level (1-6).
// Returns 0 if not a heading.
func (p *Parser) detectHeading(ct *ctypes.Paragraph, rootDoc *docx.RootDoc) int {
	if ct.Property == nil || ct.Property.Style == nil {
		return 0
	}

	styleID := ct.Property.Style.Val
	if styleID == "" {
		return 0
	}

	// Check if style is a heading style
	style := rootDoc.GetStyleByID(styleID, stypes.StyleTypeParagraph)
	if style == nil {
		// Try to detect from style name directly
		styleLower := strings.ToLower(styleID)
		if strings.Contains(styleLower, "heading") {
			// Try to extract level from style name (e.g., "Heading 1" -> 1)
			for i := 1; i <= 6; i++ {
				if strings.Contains(styleLower, fmt.Sprintf("heading %d", i)) || strings.Contains(styleLower, fmt.Sprintf("heading%d", i)) {
					return i
				}
			}
		}
		return 0
	}

	// Check style name
	styleName := ""
	if style.Name != nil {
		styleName = strings.ToLower(style.Name.Val)
	}
	for i := 1; i <= 6; i++ {
		if strings.Contains(styleName, fmt.Sprintf("heading %d", i)) || strings.Contains(styleName, fmt.Sprintf("heading%d", i)) {
			return i
		}
	}

	// Check if it's based on a heading style
	if style.BasedOn != nil {
		basedOnStyle := rootDoc.GetStyleByID(style.BasedOn.Val, stypes.StyleTypeParagraph)
		if basedOnStyle != nil && basedOnStyle.Name != nil {
			basedOnName := strings.ToLower(basedOnStyle.Name.Val)
			for i := 1; i <= 6; i++ {
				if strings.Contains(basedOnName, fmt.Sprintf("heading %d", i)) || strings.Contains(basedOnName, fmt.Sprintf("heading%d", i)) {
					return i
				}
			}
		}
	}

	return 0
}

// extractTable extracts table structure and content.
//
// WARNING: This function uses unsafe.Pointer to access unexported fields in the
// godocx library. This breaks Go's type safety guarantees and will fail silently
// if the library's internal structure changes.
//
// Why unsafe is necessary:
//  1. The godocx library (github.com/gomutex/godocx) does not provide a public API
//     for reading table content. The docx.Table type only exposes methods for
//     writing/creating tables, not reading existing table data.
//  2. The table data is stored in an unexported 'ct' field of type ctypes.Table.
//  3. Reflection alone cannot access unexported fields - reflect.Value.Interface()
//     panics when called on unexported fields.
//  4. Alternative approaches considered:
//     - Forking godocx: Would require maintaining a fork and keeping it in sync
//     - Using a different library: Would require rewriting the entire parser
//     - Requesting upstream changes: No guarantee of timeline or acceptance
//     - Using unsafe: Pragmatic solution that works with current library version
//
// Safety measures:
// 1. Reflection validation: We verify the 'ct' field exists before accessing it
// 2. Safe fallback: If reflection fails, we return an empty table and add a warning
// 3. Unit tests: TestExtractTable_StructureValidation detects if upstream structure changes
// 4. Version pinning: go.mod pins godocx version to prevent unexpected updates
//
// If this function fails silently (returns empty table), check:
// - Has godocx been updated? Check go.mod version
// - Run tests: go test -v ./internal/docx/... -run TestExtractTable_StructureValidation
// - Check DocumentData.Warnings for table extraction warnings
func (p *Parser) extractTable(table *docx.Table, data *types.DocumentData) *types.Table {
	var rows [][]types.Cell

	// Step 1: Validate structure using reflection (safe)
	// This will fail gracefully if the structure changes
	v := reflect.ValueOf(table).Elem()
	if !v.IsValid() {
		// Safe fallback: return empty table if reflection fails
		p.addWarning(data, "table", "failed to extract table: invalid table structure", nil)
		return &types.Table{Rows: rows}
	}

	ctField := v.FieldByName("ct")
	if !ctField.IsValid() {
		// Safe fallback: field doesn't exist (structure changed)
		// This is expected if godocx library internals change
		p.addWarning(data, "table", "failed to extract table: 'ct' field not found (library structure may have changed)", nil)
		return &types.Table{Rows: rows}
	}

	// Step 2: Validate field type matches expected structure
	// This helps catch type changes even if field name remains
	if ctField.Type() != reflect.TypeOf((*ctypes.Table)(nil)).Elem() {
		// Safe fallback: field type changed (structure changed)
		p.addWarning(data, "table", fmt.Sprintf("failed to extract table: 'ct' field type mismatch (expected %v, got %v)", reflect.TypeOf((*ctypes.Table)(nil)).Elem(), ctField.Type()), nil)
		return &types.Table{Rows: rows}
	}

	// Step 3: Use unsafe to access unexported field (RISKY - see warning above)
	// We can't use Interface() on unexported fields, so we use unsafe.Pointer
	// This is the only way to access the data without forking the library
	ctFieldPtr := unsafe.Pointer(ctField.UnsafeAddr())
	tableCT := *(*ctypes.Table)(ctFieldPtr)

	// Iterate through RowContents
	for _, rowContent := range tableCT.RowContents {
		if rowContent.Row == nil {
			continue
		}

		var cells []types.Cell
		row := *rowContent.Row

		// Iterate through row's cell contents
		for _, cellContent := range row.Contents {
			if cellContent.Cell == nil {
				continue
			}

			cell := *cellContent.Cell
			cellText := p.extractTextFromCellContents(cell.Contents)

			// Determine cell span (colspan/rowspan) from cell properties
			colSpan := 1
			rowSpan := 1
			if cell.Property != nil {
				if cell.Property.GridSpan != nil && cell.Property.GridSpan.Val > 0 {
					colSpan = cell.Property.GridSpan.Val
				}
				// Note: HMerge and VMerge are detected but not fully processed yet
				// - HMerge: Horizontal merge (colspan continuation) - colspan handled via GridSpan
				// - VMerge: Vertical merge (rowspan) - requires cross-row tracking for full implementation
				// For now, we use default rowSpan of 1
				_ = cell.Property.HMerge
				_ = cell.Property.VMerge
			}

			cells = append(cells, types.Cell{
				Content: cellText,
				ColSpan: colSpan,
				RowSpan: rowSpan,
			})
		}

		if len(cells) > 0 {
			rows = append(rows, cells)
		}
	}

	return &types.Table{Rows: rows}
}

// extractTextFromCellContents extracts text from cell contents (paragraphs).
func (p *Parser) extractTextFromCellContents(contents []ctypes.TCBlockContent) string {
	var text strings.Builder
	for _, content := range contents {
		if content.Paragraph != nil {
			paraText := p.extractTextFromParagraphCT(*content.Paragraph)
			if paraText != "" {
				if text.Len() > 0 {
					text.WriteString(" ")
				}
				text.WriteString(paraText)
			}
		}
		// Note: Nested tables (content.Table) are not handled here
		// They would require recursive extraction
	}
	return strings.TrimSpace(text.String())
}

// extractTextFromParagraphCT extracts text from a ctypes.Paragraph.
func (p *Parser) extractTextFromParagraphCT(para ctypes.Paragraph) string {
	var builder strings.Builder
	for _, paraChild := range para.Children {
		if paraChild.Run != nil {
			text, _ := p.extractTextFromRun(paraChild.Run)
			builder.WriteString(text)
		} else if paraChild.Link != nil {
			// Extract text from hyperlink children
			for _, linkChild := range paraChild.Link.Children {
				if linkChild.Run != nil {
					text, _ := p.extractTextFromRun(linkChild.Run)
					builder.WriteString(text)
				}
			}
		}
	}
	return builder.String()
}

// extractImages extracts images from document relationships.
// Returns extracted images and adds warnings to data for any images that failed to extract.
func (p *Parser) extractImages(rootDoc *docx.RootDoc, data *types.DocumentData) ([]types.Image, []types.Warning) {
	var images []types.Image
	imageCount := 0
	failedCount := 0

	// Iterate through document relationships to find images
	for _, rel := range rootDoc.Document.DocRels.Relationships {
		if strings.HasPrefix(rel.Type, "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image") {
			imageCount++
			// Read image file from document
			imageData, err := p.readImageFromDoc(rootDoc, rel.Target)
			if err != nil {
				failedCount++
				p.addWarning(data, "image", fmt.Sprintf("failed to extract image '%s'", rel.Target), err)
				continue // Skip images that can't be read
			}

			// Determine image format from extension
			format := "png" // Default
			if strings.HasSuffix(strings.ToLower(rel.Target), ".jpg") || strings.HasSuffix(strings.ToLower(rel.Target), ".jpeg") {
				format = "jpeg"
			} else if strings.HasSuffix(strings.ToLower(rel.Target), ".gif") {
				format = "gif"
			}

			images = append(images, types.Image{
				Data:     imageData,
				Format:   format,
				Filename: rel.Target,
				AltText:  "",
				Width:    0, // Would need to extract from image metadata
				Height:   0, // Would need to extract from image metadata
			})
		}
	}

	// Add summary warning if some images failed
	if failedCount > 0 {
		p.addWarning(data, "image", fmt.Sprintf("failed to extract %d of %d images", failedCount, imageCount), nil)
	}

	return images, nil
}

// readImageFromDoc reads image data from the document's file map.
func (p *Parser) readImageFromDoc(rootDoc *docx.RootDoc, imagePath string) ([]byte, error) {
	// Access the file map to read image data
	// The image path is relative to the document root
	// We need to construct the full path and read from FileMap
	filePath := "word/" + imagePath
	fileData, ok := rootDoc.FileMap.Load(filePath)
	if !ok {
		return nil, fmt.Errorf("image file not found: %s", filePath)
	}

	fileBytes, ok := fileData.([]byte)
	if !ok {
		return nil, fmt.Errorf("invalid file data type for: %s", filePath)
	}

	return fileBytes, nil
}
