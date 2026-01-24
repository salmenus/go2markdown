# go2markdown

[![Go Reference](https://pkg.go.dev/badge/github.com/edamplified/go2markdown.svg)](https://pkg.go.dev/github.com/edamplified/go2markdown)
[![Go Report Card](https://goreportcard.com/badge/github.com/edamplified/go2markdown)](https://goreportcard.com/report/github.com/edamplified/go2markdown)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**go2markdown** is an open-source Go library for converting DOCX and PDF files to Markdown format. It provides a clean, comprehensive API for document conversion with no CGO or system dependencies required.

---

## Overview

go2markdown enables programmatic conversion of Microsoft Word documents (DOCX) and PDF files to Markdown format. Built with production-ready code, comprehensive test coverage, and a focus on clean, idiomatic Go design.

**Key Features:**
- DOCX to Markdown conversion
- PDF to Markdown conversion
- Pure Go implementation with no CGO or system dependencies
- Published to [pkg.go.dev](https://pkg.go.dev/github.com/edamplified/go2markdown)
- MIT licensed with Apache 2.0 compatible dependencies

---

## Installation

```bash
go get github.com/edamplified/go2markdown
```

---

## Quick Start

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/edamplified/go2markdown"
)

func main() {
    // Convert DOCX to Markdown
    markdown, err := go2markdown.ConvertDOCX("document.docx")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(markdown)
    
    // Convert PDF to Markdown
    markdown, err = go2markdown.ConvertPDF("document.pdf")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(markdown)
}
```

---

## Documentation

Full API documentation and examples are available on [pkg.go.dev](https://pkg.go.dev/github.com/edamplified/go2markdown):

- [API Reference](https://pkg.go.dev/github.com/edamplified/go2markdown)
- [Examples](https://pkg.go.dev/github.com/edamplified/go2markdown#pkg-examples)
- [Package Documentation](https://pkg.go.dev/github.com/edamplified/go2markdown)

---

## Dependencies

This library uses the following Go-native libraries:

- **[godocx](https://github.com/gomutex/godocx)** (MIT License) - DOCX parsing and manipulation
- **[pdfcpu](https://github.com/pdfcpu/pdfcpu)** (Apache 2.0 License) - PDF processing and extraction

See [NOTICE](NOTICE) for third-party license information and attribution.

---

## Requirements

- Go 1.25 or later

---

## Development Status

This library is built based on learnings from a comprehensive prototype that evaluated various Go libraries for document conversion. The implementation focuses on:

- Clean, idiomatic Go code following best practices
- Comprehensive test coverage with race detection
- Production-ready error handling
- Well-documented API with examples
- Performance optimization

---

## Contributing

Contributions are welcome. Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines on code style, testing requirements, and the contribution process.

**Popular ways to contribute:**
- Report bugs and suggest features
- Improve documentation
- Add test coverage
- Contribute code improvements

**Get involved:**
- [Join Discussions](https://github.com/EdAmplified/go2markdown/discussions) - Share ideas and feedback
- [Report Issues](https://github.com/EdAmplified/go2markdown/issues) - Bugs and feature requests
- [Read Contributing Guide](./CONTRIBUTING.md) - Full contributor workflow

---

## License

This project is licensed under the MIT License. See [LICENSE.md](LICENSE.md) for the full license text.

Third-party dependencies are licensed under MIT and Apache 2.0. See [NOTICE](NOTICE) for detailed attribution.

---

## Support

- [Documentation](https://pkg.go.dev/github.com/edamplified/go2markdown) - Full API reference
- [Issue Tracker](https://github.com/EdAmplified/go2markdown/issues) - Report bugs or request features
- [Discussions](https://github.com/EdAmplified/go2markdown/discussions) - Ask questions and share ideas

---

## Related Projects

This library was developed based on learnings from a prototype project that evaluated various Go libraries for document conversion. The final implementation uses MIT and Apache 2.0 licensed dependencies for maximum compatibility.

---

**Note:** This library is published to [pkg.go.dev](https://pkg.go.dev) and can be imported as a standard Go module.
