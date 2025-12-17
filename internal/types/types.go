package types

// DocumentData represents extracted document content from DOCX or PDF files.
// This is the common data structure used by both parsers before conversion to Markdown.
type DocumentData struct {
	Headings   []Heading
	Paragraphs []Paragraph
	Tables     []Table
	Images     []Image
	Lists      []List    // DOCX only
	Links      []Link    // DOCX only
	Warnings   []Warning // Parsing warnings (non-fatal issues)
}

// Warning represents a non-fatal parsing issue that occurred during document extraction.
// Warnings allow users to know about partial failures (e.g., failed image extraction,
// table extraction issues) without failing the entire parse operation.
type Warning struct {
	Category string // Category of warning: "image", "table", "link", "close", etc.
	Message  string // Human-readable warning message
	Error    error  // Optional underlying error (nil if no error)
}

// Heading represents a document heading with its level (1-6).
type Heading struct {
	Level int // 1-6 for H1-H6
	Text  string
}

// Paragraph represents a paragraph with optional formatting.
type Paragraph struct {
	Text       string
	Formatting Formatting
}

// Table represents a table with rows and cells.
type Table struct {
	Rows [][]Cell
}

// Cell represents a table cell with optional merged cell information.
type Cell struct {
	Content string
	ColSpan int // For merged cells (DOCX), 1 if not merged
	RowSpan int // For merged cells (DOCX), 1 if not merged
}

// Image represents an extracted image from the document.
type Image struct {
	Data     []byte
	Format   string // "png", "jpeg", "gif", etc.
	Filename string
	AltText  string
	Width    int
	Height   int
}

// List represents a list (ordered or unordered) with items.
type List struct {
	Ordered bool
	Items   []ListItem
}

// ListItem represents a single item in a list.
type ListItem struct {
	Text  string
	Level int // Nesting level (0 = top level)
}

// Link represents a hyperlink.
type Link struct {
	Text string
	URL  string
}

// Formatting represents text formatting attributes.
type Formatting struct {
	Bold      bool
	Italic    bool
	Underline bool
	Code      bool
}
