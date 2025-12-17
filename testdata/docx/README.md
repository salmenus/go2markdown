# DOCX Test Files

Place your DOCX test files in this directory to test the parser.

## Testing with a DOCX File

To test the parser with any DOCX file, use the `DOCX_FILE` environment variable:

```bash
DOCX_FILE=/path/to/your/document.docx go test -run TestParser_WithRealFile ./internal/docx/... -v
```

### Example

```bash
DOCX_FILE=/home/ubuntu/projects/EdAmplified/testdata/docx/sample-files.com-basic-text.docx go test -run TestParser_WithRealFile ./internal/docx/... -v
```

This will:
- Parse the DOCX file
- Display extracted content (headings, paragraphs, tables, lists, links, images)
- Show formatting information
- Print detailed output of all extracted elements

## Test File Suggestions

For comprehensive testing, create DOCX files with:

1. **Basic Document** - Simple paragraphs and headings (H1-H3)
2. **With Tables** - Simple tables, merged cells, formatted tables
3. **With Images** - Multiple embedded images (PNG, JPEG)
4. **Complex Document** - Multiple heading levels, nested lists, mixed formatting, links, tables, and images

## Creating Test Files

You can create test DOCX files using:
- Microsoft Word
- LibreOffice Writer
- Google Docs (export as DOCX)
- Any other DOCX-compatible editor

Make sure to include the features you want to test (headings, tables, images, etc.).

