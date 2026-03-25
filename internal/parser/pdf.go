package parser

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/ledongthuc/pdf"
)

func parsePDF(content []byte, filename string) (*ParsedDocument, error) {
	reader := bytes.NewReader(content)
	pdfReader, err := pdf.NewReader(reader, int64(len(content)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse PDF: %w", err)
	}

	var textParts []string
	numPages := pdfReader.NumPage()
	for i := 1; i <= numPages; i++ {
		page := pdfReader.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		textParts = append(textParts, text)
	}

	return &ParsedDocument{
		Filename:     filename,
		DocumentType: TypePDF,
		TextContent:  strings.Join(textParts, "\n\n"),
		PageCount:    numPages,
	}, nil
}
