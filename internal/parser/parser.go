package parser

import (
	"fmt"
	"path/filepath"
	"strings"
)

type DocumentType string

const (
	TypePDF  DocumentType = "pdf"
	TypeCSV  DocumentType = "csv"
	TypeDOCX DocumentType = "docx"
)

type ParsedDocument struct {
	Filename     string
	DocumentType DocumentType
	TextContent  string
	PageCount    int
	RowCount     int
}

func DetectType(filename string) (DocumentType, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".pdf":
		return TypePDF, nil
	case ".csv":
		return TypeCSV, nil
	case ".docx", ".doc":
		return TypeDOCX, nil
	default:
		return "", fmt.Errorf("unsupported document format: %s", ext)
	}
}

func Parse(content []byte, filename string) (*ParsedDocument, error) {
	docType, err := DetectType(filename)
	if err != nil {
		return nil, err
	}
	switch docType {
	case TypePDF:
		return parsePDF(content, filename)
	case TypeCSV:
		return parseCSV(content, filename)
	case TypeDOCX:
		return parseDOCX(content, filename)
	default:
		return nil, fmt.Errorf("unsupported document format: %s", docType)
	}
}
