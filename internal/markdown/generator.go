package markdown

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/edamplified/go2markdown/internal/types"
)

// Generator converts structured document data to CommonMark-compatible Markdown.
// It formats headings, paragraphs, tables, images, lists, and links according to
// the CommonMark 0.30 specification.
type Generator struct {
	ImageBasePath string // Base path for image references (e.g., "images")
	EscapeHTML    bool   // Whether to escape HTML characters (default: false)
}

// NewGenerator creates a new Markdown generator with the specified image base path.
// The imageBasePath is used to construct relative paths for image references in
// the generated Markdown.
func NewGenerator(imageBasePath string) *Generator {
	return &Generator{
		ImageBasePath: imageBasePath,
		EscapeHTML:    false,
	}
}

// Generate converts document data to a Markdown string.
// Elements are formatted in the order they appear in the document data.
// If Elements is populated, it preserves document order. Otherwise, it falls back
// to processing by type (headings, then paragraphs, then tables, etc.).
// The output follows CommonMark 0.30 specification and is well-formatted with
// appropriate spacing between elements.
func (g *Generator) Generate(data *types.DocumentData) (string, error) {
	if data == nil {
		return "", fmt.Errorf("document data is nil")
	}

	var buf strings.Builder

	// If Elements slice is populated, use it to preserve document order
	if len(data.Elements) > 0 {
		for _, elem := range data.Elements {
			var formatted string
			switch elem.Type {
			case types.ElementTypeHeading:
				if elem.Heading != nil {
					formatted = g.formatHeading(*elem.Heading)
				}
			case types.ElementTypeParagraph:
				if elem.Paragraph != nil {
					formatted = g.formatParagraph(*elem.Paragraph)
				}
			case types.ElementTypeTable:
				if elem.Table != nil {
					formatted = g.formatTable(*elem.Table)
				}
			case types.ElementTypeImage:
				if elem.Image != nil {
					formatted = g.formatImage(*elem.Image)
				}
			case types.ElementTypeList:
				if elem.List != nil {
					formatted = g.formatList(*elem.List)
				}
			case types.ElementTypeLink:
				if elem.Link != nil {
					formatted = g.formatLink(*elem.Link)
				}
			}

			if formatted != "" {
				buf.WriteString(formatted)
				buf.WriteString("\n\n")
			}
		}
	} else {
		// Fallback to old behavior if Elements is not populated (for backward compatibility)
		// Generate headings
		for _, heading := range data.Headings {
			formatted := g.formatHeading(heading)
			if formatted != "" {
				buf.WriteString(formatted)
				buf.WriteString("\n\n")
			}
		}

		// Generate paragraphs
		for _, para := range data.Paragraphs {
			formatted := g.formatParagraph(para)
			if formatted != "" {
				buf.WriteString(formatted)
				buf.WriteString("\n\n")
			}
		}

		// Generate tables
		for _, table := range data.Tables {
			formatted := g.formatTable(table)
			if formatted != "" {
				buf.WriteString(formatted)
				buf.WriteString("\n\n")
			}
		}

		// Generate images
		for _, img := range data.Images {
			formatted := g.formatImage(img)
			if formatted != "" {
				buf.WriteString(formatted)
				buf.WriteString("\n\n")
			}
		}

		// Generate lists (if present)
		for _, list := range data.Lists {
			formatted := g.formatList(list)
			if formatted != "" {
				buf.WriteString(formatted)
				buf.WriteString("\n\n")
			}
		}

		// Generate links (if present)
		for _, link := range data.Links {
			formatted := g.formatLink(link)
			if formatted != "" {
				buf.WriteString(formatted)
				buf.WriteString("\n\n")
			}
		}
	}

	// Trim trailing newlines but ensure exactly one trailing newline
	result := strings.TrimRight(buf.String(), "\n")
	if result != "" {
		result += "\n\n"
	}

	return result, nil
}

// formatHeading formats a heading according to Markdown syntax.
// Headings use # prefix with level 1-6.
// Empty headings are skipped.
func (g *Generator) formatHeading(h types.Heading) string {
	text := strings.TrimSpace(h.Text)
	if text == "" {
		return ""
	}

	// Validate heading level
	level := h.Level
	if level < 1 {
		level = 1
	}
	if level > 6 {
		level = 6
	}

	// Escape heading text (escape # characters)
	text = escapeHeadingText(text)

	prefix := strings.Repeat("#", level)
	return fmt.Sprintf("%s %s", prefix, text)
}

// formatParagraph formats a paragraph with optional inline formatting.
// Empty paragraphs or paragraphs with only whitespace are skipped.
func (g *Generator) formatParagraph(p types.Paragraph) string {
	text := strings.TrimSpace(p.Text)
	if text == "" {
		return ""
	}

	// Apply inline formatting (bold, italic, code)
	text = g.applyFormatting(text, p.Formatting)

	return text
}

// formatTable formats a table according to Markdown table syntax.
// The first row is treated as the header row.
// Empty tables are skipped.
func (g *Generator) formatTable(t types.Table) string {
	if len(t.Rows) == 0 {
		return ""
	}

	var buf strings.Builder

	// Generate header row
	header := t.Rows[0]
	if len(header) > 0 {
		buf.WriteString("|")
		for _, cell := range header {
			content := escapeTableCell(cell.Content)
			buf.WriteString(" ")
			buf.WriteString(content)
			buf.WriteString(" |")
		}
		buf.WriteString("\n")

		// Generate separator row
		buf.WriteString("|")
		for range header {
			buf.WriteString(" --- |")
		}
		buf.WriteString("\n")
	}

	// Generate data rows
	for _, row := range t.Rows[1:] {
		if len(row) == 0 {
			continue
		}

		buf.WriteString("|")
		for _, cell := range row {
			content := escapeTableCell(cell.Content)
			buf.WriteString(" ")
			buf.WriteString(content)
			buf.WriteString(" |")
		}
		buf.WriteString("\n")
	}

	return buf.String()
}

// formatImage formats an image according to Markdown image syntax.
// The image path is constructed relative to the ImageBasePath.
// Empty images are skipped.
func (g *Generator) formatImage(img types.Image) string {
	if img.Filename == "" {
		return ""
	}

	// Construct image path relative to base path
	var relPath string
	if g.ImageBasePath != "" {
		relPath = filepath.Join(g.ImageBasePath, img.Filename)
		// Normalize path separators for cross-platform compatibility
		relPath = filepath.ToSlash(relPath)
	} else {
		relPath = img.Filename
	}

	// Use alt text if available, otherwise use filename
	altText := img.AltText
	if altText == "" {
		altText = img.Filename
	}

	// Escape alt text
	altText = escapeAltText(altText)

	return fmt.Sprintf("![%s](%s)", altText, relPath)
}

// formatList formats a list (ordered or unordered) with nested items.
// Empty lists are skipped.
func (g *Generator) formatList(list types.List) string {
	if len(list.Items) == 0 {
		return ""
	}

	var buf strings.Builder

	for i, item := range list.Items {
		// Calculate indentation based on nesting level
		indent := strings.Repeat("  ", item.Level)

		text := strings.TrimSpace(item.Text)
		if text == "" {
			continue
		}

		if list.Ordered {
			// Ordered list: use 1-based index (not item number from source)
			buf.WriteString(fmt.Sprintf("%s%d. %s\n", indent, i+1, text))
		} else {
			// Unordered list: use dash marker
			buf.WriteString(fmt.Sprintf("%s- %s\n", indent, text))
		}
	}

	return strings.TrimRight(buf.String(), "\n")
}

// formatLink formats a hyperlink according to Markdown link syntax.
// Empty links are skipped.
func (g *Generator) formatLink(link types.Link) string {
	if link.URL == "" {
		return ""
	}

	text := link.Text
	if text == "" {
		text = link.URL // Use URL as text if no text provided
	}

	// Escape link text
	text = escapeLinkText(text)

	return fmt.Sprintf("[%s](%s)", text, link.URL)
}

// applyFormatting applies inline formatting to text according to Markdown syntax.
// Formatting is applied in order: code, bold+italic+underline, bold+italic, bold+underline,
// italic+underline, bold, italic, underline.
// Code formatting takes precedence and prevents other formatting.
// Underline is handled using HTML <u> tags since standard Markdown doesn't support it.
func (g *Generator) applyFormatting(text string, f types.Formatting) string {
	if f.Code {
		// Code formatting takes precedence
		return fmt.Sprintf("`%s`", escapeCodeText(text))
	}

	// Apply combinations of bold, italic, and underline
	if f.Bold && f.Italic && f.Underline {
		// Bold + Italic + Underline: ***text*** wrapped in <u>
		return fmt.Sprintf("<u>***%s***</u>", escapeFormattingText(text))
	}
	if f.Bold && f.Italic {
		return fmt.Sprintf("***%s***", escapeFormattingText(text))
	}
	if f.Bold && f.Underline {
		// Bold + Underline: **text** wrapped in <u>
		return fmt.Sprintf("<u>**%s**</u>", escapeFormattingText(text))
	}
	if f.Italic && f.Underline {
		// Italic + Underline: *text* wrapped in <u>
		return fmt.Sprintf("<u>*%s*</u>", escapeFormattingText(text))
	}
	if f.Bold {
		return fmt.Sprintf("**%s**", escapeFormattingText(text))
	}
	if f.Italic {
		return fmt.Sprintf("*%s*", escapeFormattingText(text))
	}
	if f.Underline {
		// Underline using HTML <u> tag
		return fmt.Sprintf("<u>%s</u>", escapeHTMLText(text))
	}

	return text
}
