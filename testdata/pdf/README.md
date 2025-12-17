# PDF Test Files

Place your PDF test files in this directory to test the parser.

## Testing with a PDF File

**Important**: Run tests from the module root directory (`go2markdown/`), not from subdirectories.

To test the parser with any PDF file, use the `PDF_FILE` environment variable:

```bash
# From the go2markdown/ directory
cd /path/to/go2markdown
PDF_FILE=/path/to/your/document.pdf go test -run TestParser_WithRealFile ./internal/pdf/... -v
```

### Example

```bash
# From the go2markdown/ directory
cd /home/ubuntu/projects/EdAmplified/go2markdown
PDF_FILE=testdata/pdf/simple.pdf go test -run TestParser_WithRealFile ./internal/pdf/... -v
```

### Alternative: Using absolute path

```bash
# From any directory
PDF_FILE=/home/ubuntu/projects/EdAmplified/go2markdown/testdata/pdf/simple.pdf go test -run TestParser_WithRealFile github.com/edamplified/go2markdown/internal/pdf/... -v
```

### If you're in a subdirectory

If you're in `go2markdown/internal/pdf/`, you can run:

```bash
# From go2markdown/internal/pdf/
PDF_FILE=../../testdata/pdf/simple.pdf go test -run TestParser_WithRealFile . -v
```

This will:
- Parse the PDF file
- Display extracted content (headings, paragraphs, tables, images)
- Show formatting information
- Print detailed output of all extracted elements
- Display warnings if any issues occurred during parsing

## Test File Suggestions

For comprehensive testing, create PDF files with:

1. **Basic Document** - Simple paragraphs and headings (detected via font size heuristics)
2. **With Tables** - Simple tables, complex tables, tables with borders
3. **With Images** - Multiple embedded images (PNG, JPEG)
4. **Complex Layout** - Multiple columns, complex formatting, mixed content
5. **Multi-page Document** - Documents spanning multiple pages
6. **Text-based PDF** - PDFs with selectable text (not scanned images)

## Creating Test Files

You can create test PDF files using:
- Microsoft Word (Save as PDF)
- LibreOffice Writer (Export as PDF)
- Google Docs (Download as PDF)
- LaTeX (compile to PDF)
- Any other PDF-compatible editor

Make sure to include the features you want to test (headings, tables, images, etc.).

## Known Limitations

### Text Extraction
- ✅ Works well with text-based PDFs
- ⚠️ Scanned PDFs (image-based) require OCR and won't extract text
- ⚠️ Encrypted PDFs may not be extractable

### Heading Detection
- Uses heuristic-based detection (font size, weight, position)
- May have false positives/negatives depending on PDF structure
- Accuracy: ~70-80% (as specified in the PDF library spec)

### Table Extraction
- Uses layout analysis to detect table-like structures
- Works best with clear table boundaries
- Complex tables may not be detected perfectly
- Accuracy: ~60-80% for simple tables, ~40-60% for complex tables

### Image Extraction
- ✅ Extracts embedded raster images (JPEG, PNG) successfully
- ⚠️ Uses `pdfcpu`'s `ExtractImagesRaw` which has limitations:
  - May not extract all images from a PDF (only finds embedded raster images)
  - Vector graphics (charts, diagrams) are not extracted
  - Images stored as slices/tiles may be missed
  - Images embedded in complex structures may not be detected
- If a PDF contains multiple images but only some are extracted, this is a limitation of the `pdfcpu` library, not the parser code
- ✅ Supports PNG, JPEG formats
- ✅ Provides image dimensions and format information

## Current Test Files

The following test files are included:

- `simple.pdf` - Basic PDF with simple structure
- `basic-text.pdf` - Text-heavy document
- `dev-example.pdf` - Development example document
- `sample-report.pdf` - Sample report with tables and images
- `complex-layout.pdf` - Complex layout with multiple elements
- `large-doc.pdf` - Large document (skipped in regular tests)

## Running Tests

**Note**: All commands should be run from the `go2markdown/` module root directory.

### Test with a specific file:
```bash
# From go2markdown/ directory
PDF_FILE=testdata/pdf/your-file.pdf go test -run TestParser_WithRealFile ./internal/pdf/... -v
```

### Test all files in testdata:
```bash
# From go2markdown/ directory
go test -run TestParse_WithRealFiles ./internal/pdf/... -v
```

### Test specific file from testdata:
```bash
# From go2markdown/ directory
go test -run TestParse_WithRealFiles/simple ./internal/pdf/... -v
```

### Troubleshooting

If you get an error like `pattern ./internal/pdf/...: lstat ./internal/pdf/: no such file or directory`:
- Make sure you're in the `go2markdown/` directory (module root)
- Check that `go.mod` exists in the current directory
- Use `pwd` to verify your current location

