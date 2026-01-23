package go2markdown

import (
	"fmt"

	"github.com/edamplified/go2markdown/internal/docx"
	"github.com/edamplified/go2markdown/internal/markdown"
	"github.com/edamplified/go2markdown/internal/pdf"
)

// ConvertDOCX converts a DOCX file to Markdown.
func ConvertDOCX(path string) (string, error) {
	parser := docx.NewParser()
	data, err := parser.Parse(path)
	if err != nil {
		return "", err
	}

	generator := markdown.NewGenerator("")
	return generator.Generate(data)
}

// ConvertPDF converts a PDF file to Markdown.
func ConvertPDF(path string) (string, error) {
	parser := pdf.NewParser()
	data, err := parser.Parse(path)
	if err != nil {
		return "", err
	}

	generator := markdown.NewGenerator("")
	markdownText, err := generator.Generate(data)
	if err != nil {
		return "", err
	}

	if markdownText == "" {
		return "", fmt.Errorf("no content extracted from PDF")
	}

	return markdownText, nil
}
