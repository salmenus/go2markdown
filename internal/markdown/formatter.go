package markdown

import (
	"strings"
)

// escapeHeadingText escapes special characters in heading text.
// The # character needs to be escaped when it appears in heading text.
func escapeHeadingText(text string) string {
	// Escape # characters that are not part of the heading syntax
	return strings.ReplaceAll(text, "#", "\\#")
}

// escapeAltText escapes special characters in image alt text.
// The ] and ! characters need to be escaped in alt text.
func escapeAltText(text string) string {
	text = strings.ReplaceAll(text, "]", "\\]")
	text = strings.ReplaceAll(text, "!", "\\!")
	return text
}

// escapeLinkText escapes special characters in link text.
// The ] character needs to be escaped in link text.
func escapeLinkText(text string) string {
	return strings.ReplaceAll(text, "]", "\\]")
}

// escapeTableCell escapes special characters in table cell content.
// Pipes (|) and newlines need special handling in table cells.
func escapeTableCell(text string) string {
	// Remove newlines (replace with space)
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "\r", " ")
	// Escape pipes
	text = strings.ReplaceAll(text, "|", "\\|")
	// Trim whitespace
	return strings.TrimSpace(text)
}

// escapeCodeText escapes backticks in code text.
// Backticks need to be escaped when they appear in inline code.
func escapeCodeText(text string) string {
	// Escape backticks
	return strings.ReplaceAll(text, "`", "\\`")
}

// escapeFormattingText escapes special characters that could interfere with
// Markdown formatting (bold, italic).
// Asterisks and underscores need to be escaped when they appear in formatted text.
func escapeFormattingText(text string) string {
	// Don't escape if text already contains formatting markers
	// This is a simple approach - more sophisticated parsing would be needed
	// to handle nested formatting correctly
	text = strings.ReplaceAll(text, "\\", "\\\\")
	text = strings.ReplaceAll(text, "*", "\\*")
	text = strings.ReplaceAll(text, "_", "\\_")
	return text
}

// escapeHTMLText escapes HTML special characters in text that will be placed inside HTML tags.
// This prevents HTML injection and ensures proper rendering.
func escapeHTMLText(text string) string {
	text = strings.ReplaceAll(text, "&", "&amp;")
	text = strings.ReplaceAll(text, "<", "&lt;")
	text = strings.ReplaceAll(text, ">", "&gt;")
	return text
}
