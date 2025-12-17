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

// Parser handles DOCX parsing and content extraction.
type Parser struct{}

// NewParser creates a new DOCX parser instance.
func NewParser() *Parser {
	return &Parser{}
}

// Parse extracts content from a DOCX file and returns structured document data.
func (p *Parser) Parse(filePath string) (*types.DocumentData, error) {
	rootDoc, err := godocx.OpenDocument(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open DOCX file: %w", err)
	}
	defer rootDoc.Close()

	if rootDoc.Document == nil || rootDoc.Document.Body == nil {
		return nil, fmt.Errorf("document body is empty")
	}

	data := &types.DocumentData{}

	// Extract content from document body
	for _, child := range rootDoc.Document.Body.Children {
		if child.Para != nil {
			// Extract paragraph content
			p.extractParagraphContent(child.Para, rootDoc, data)
		} else if child.Table != nil {
			// Extract table content
			table := p.extractTable(child.Table)
			if table != nil {
				data.Tables = append(data.Tables, *table)
			}
		}
	}

	// Extract images from relationships
	images, err := p.extractImages(rootDoc)
	if err != nil {
		// Log error but don't fail - images are optional
		_ = err
	} else {
		data.Images = images
	}

	return data, nil
}

// extractParagraphContent extracts content from a paragraph, including headings, text, lists, and links.
func (p *Parser) extractParagraphContent(para *docx.Paragraph, rootDoc *docx.RootDoc, data *types.DocumentData) {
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
			data.Headings = append(data.Headings, types.Heading{
				Level: headingLevel,
				Text:  text,
			})
		}
		return
	}

	// Check if paragraph is a list item
	if ct.Property != nil && ct.Property.NumProp != nil {
		isList = true
		if ct.Property.NumProp.ILvl != nil {
			listLevel = int(ct.Property.NumProp.ILvl.Val)
		}
		// Determine if ordered or unordered (simplified - would need to check numbering definition)
		listOrdered = true // Default to ordered, could be improved
	}

	// Extract content from paragraph children
	for _, paraChild := range ct.Children {
		if paraChild.Run != nil {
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
			data.Lists = append(data.Lists, types.List{
				Ordered: listOrdered,
				Items:   []types.ListItem{},
			})
			listIndex = len(data.Lists) - 1
		}

		data.Lists[listIndex].Items = append(data.Lists[listIndex].Items, types.ListItem{
			Text:  text,
			Level: listLevel,
		})
	} else {
		// Add as regular paragraph
		data.Paragraphs = append(data.Paragraphs, types.Paragraph{
			Text:       text,
			Formatting: formatting,
		})
	}

	// Add links
	data.Links = append(data.Links, links...)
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
		if runChild.Text != nil {
			builder.WriteString(runChild.Text.Text)
		} else if runChild.Break != nil {
			builder.WriteString("\n")
		} else if runChild.Tab != nil {
			builder.WriteString("\t")
		}
	}

	return builder.String(), formatting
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
// Note: The godocx library doesn't expose a public API for reading table content,
// so we use reflection to access the unexported 'ct' field. This is a pragmatic
// solution when the library API is incomplete.
func (p *Parser) extractTable(table *docx.Table) *types.Table {
	var rows [][]types.Cell

	// Access table complex type using reflection to access unexported 'ct' field
	// The Table struct has an unexported 'ct' field of type ctypes.Table
	v := reflect.ValueOf(table).Elem()
	ctField := v.FieldByName("ct")
	if !ctField.IsValid() {
		// If we can't access the field, return empty table
		return &types.Table{Rows: rows}
	}

	// Use unsafe to access the unexported field value
	// We can't use Interface() on unexported fields, so we use unsafe.Pointer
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
				// Check for horizontal merge (colspan continuation)
				if cell.Property.HMerge != nil && cell.Property.HMerge.Val != nil {
					// If Val is "continue", this cell is part of a merged region
					// The actual colspan is determined by GridSpan on the first cell
					// For now, we keep colSpan from GridSpan
				}
				// Check for vertical merge (rowspan)
				if cell.Property.VMerge != nil && cell.Property.VMerge.Val != nil {
					// If Val is "restart", this is the start of a vertical merge
					// If Val is "continue", this cell continues a vertical merge
					// RowSpan calculation is complex and requires tracking across rows
					// For now, we use default rowSpan of 1
				}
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
func (p *Parser) extractImages(rootDoc *docx.RootDoc) ([]types.Image, error) {
	var images []types.Image

	// Iterate through document relationships to find images
	for _, rel := range rootDoc.Document.DocRels.Relationships {
		if strings.HasPrefix(rel.Type, "http://schemas.openxmlformats.org/officeDocument/2006/relationships/image") {
			// Read image file from document
			imageData, err := p.readImageFromDoc(rootDoc, rel.Target)
			if err != nil {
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
