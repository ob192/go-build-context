package converter

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
)

// ConvertPPTX converts a PPTX file to plain text using standard library
func ConvertPPTX(inputPath string) (string, error) {
	// Open the PPTX file as a ZIP archive
	r, err := zip.OpenReader(inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to open PPTX file: %w", err)
	}
	defer r.Close()

	var result strings.Builder
	slideNum := 1

	// Iterate through files in the archive
	for _, f := range r.File {
		// Look for slide XML files
		if strings.HasPrefix(f.Name, "ppt/slides/slide") && strings.HasSuffix(f.Name, ".xml") {
			text, err := extractTextFromSlide(f)
			if err != nil {
				continue // Skip slides that can't be parsed
			}

			if text != "" {
				result.WriteString(fmt.Sprintf("=== Slide %d ===\n\n", slideNum))
				result.WriteString(text)
				result.WriteString("\n\n")
				slideNum++
			}
		}
	}

	if result.Len() == 0 {
		return "", fmt.Errorf("no slides found in PPTX file")
	}

	return result.String(), nil
}

func extractTextFromSlide(f *zip.File) (string, error) {
	rc, err := f.Open()
	if err != nil {
		return "", err
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return "", err
	}

	// Parse the XML
	var slide struct {
		XMLName xml.Name `xml:"sld"`
		CSld    struct {
			SpTree struct {
				Shapes []struct {
					TxBody struct {
						Paragraphs []struct {
							Runs []struct {
								Text string `xml:"t"`
							} `xml:"r"`
						} `xml:"p"`
					} `xml:"txBody"`
				} `xml:"sp"`
			} `xml:"spTree"`
		} `xml:"cSld"`
	}

	if err := xml.Unmarshal(data, &slide); err != nil {
		return "", err
	}

	var texts []string
	for _, shape := range slide.CSld.SpTree.Shapes {
		for _, para := range shape.TxBody.Paragraphs {
			var paraText strings.Builder
			for _, run := range para.Runs {
				paraText.WriteString(run.Text)
			}
			text := strings.TrimSpace(paraText.String())
			if text != "" {
				texts = append(texts, text)
			}
		}
	}

	return strings.Join(texts, "\n"), nil
}
