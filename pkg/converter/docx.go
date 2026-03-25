package converter

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// ConvertDOCX converts a DOCX file to plain text using standard library
func ConvertDOCX(inputPath string) (string, error) {
	// Open the DOCX file as a ZIP archive
	r, err := zip.OpenReader(inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to open DOCX file: %w", err)
	}
	defer r.Close()

	// Find and read the document.xml file
	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			text, err := extractTextFromDocumentXML(f)
			if err != nil {
				return "", fmt.Errorf("failed to extract text: %w", err)
			}
			return cleanDocxContent(text), nil
		}
	}

	return "", fmt.Errorf("document.xml not found in DOCX file")
}

func extractTextFromDocumentXML(f *zip.File) (string, error) {
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}

	// Parse the XML structure
	var doc struct {
		XMLName xml.Name `xml:"document"`
		Body    struct {
			Paragraphs []struct {
				Runs []struct {
					Text  string    `xml:"t"`
					Tab   *struct{} `xml:"tab"`
					Break *struct{} `xml:"br"`
				} `xml:"r"`
				// Handle hyperlinks
				Hyperlinks []struct {
					Runs []struct {
						Text string `xml:"t"`
					} `xml:"r"`
				} `xml:"hyperlink"`
			} `xml:"p"`
			// Handle tables
			Tables []struct {
				Rows []struct {
					Cells []struct {
						Paragraphs []struct {
							Runs []struct {
								Text string `xml:"t"`
							} `xml:"r"`
						} `xml:"p"`
					} `xml:"tc"`
				} `xml:"tr"`
			} `xml:"tbl"`
		} `xml:"body"`
	}

	if err := xml.Unmarshal(data, &doc); err != nil {
		return "", err
	}

	var result strings.Builder

	// Extract text from paragraphs
	for _, para := range doc.Body.Paragraphs {
		var paraText strings.Builder

		// Regular runs
		for _, run := range para.Runs {
			if run.Tab != nil {
				paraText.WriteString("\t")
			} else if run.Break != nil {
				paraText.WriteString("\n")
			} else {
				paraText.WriteString(run.Text)
			}
		}

		// Hyperlink runs
		for _, hyperlink := range para.Hyperlinks {
			for _, run := range hyperlink.Runs {
				paraText.WriteString(run.Text)
			}
		}

		text := strings.TrimSpace(paraText.String())
		if text != "" {
			result.WriteString(text)
			result.WriteString("\n")
		}
	}

	// Extract text from tables
	for _, table := range doc.Body.Tables {
		result.WriteString("\n[TABLE]\n")
		for _, row := range table.Rows {
			var rowText []string
			for _, cell := range row.Cells {
				var cellText strings.Builder
				for _, para := range cell.Paragraphs {
					for _, run := range para.Runs {
						cellText.WriteString(run.Text)
					}
				}
				rowText = append(rowText, strings.TrimSpace(cellText.String()))
			}
			result.WriteString(strings.Join(rowText, " | "))
			result.WriteString("\n")
		}
		result.WriteString("\n")
	}

	return result.String(), nil
}

func cleanDocxContent(content string) string {
	// Remove excessive whitespace
	lines := strings.Split(content, "\n")
	var cleaned []string

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleaned = append(cleaned, line)
		}
	}

	return strings.Join(cleaned, "\n")
}
