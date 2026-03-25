package parser

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
)

func parseCSV(content []byte, filename string) (*ParsedDocument, error) {
	reader := csv.NewReader(bytes.NewReader(content))
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to parse CSV: %w", err)
	}

	var lines []string
	for _, record := range records {
		lines = append(lines, strings.Join(record, " | "))
	}

	return &ParsedDocument{
		Filename:     filename,
		DocumentType: TypeCSV,
		TextContent:  strings.Join(lines, "\n"),
		RowCount:     len(records),
	}, nil
}
