package converter

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ConvertXLSX converts an XLSX file to CSV format using standard library
func ConvertXLSX(inputPath string) (string, error) {
	// Open the XLSX file as a ZIP archive
	r, err := zip.OpenReader(inputPath)
	if err != nil {
		return "", fmt.Errorf("failed to open XLSX file: %w", err)
	}
	defer r.Close()

	// Parse workbook to get sheet names
	sheets, err := parseWorkbook(r)
	if err != nil {
		return "", fmt.Errorf("failed to parse workbook: %w", err)
	}

	// Parse shared strings
	sharedStrings, err := parseSharedStrings(r)
	if err != nil {
		// Not all XLSX files have shared strings, so this is not fatal
		sharedStrings = []string{}
	}

	var result strings.Builder

	// Process each sheet
	for _, sheet := range sheets {
		sheetData, err := parseSheet(r, sheet.Path, sharedStrings)
		if err != nil {
			continue // Skip sheets that can't be parsed
		}

		result.WriteString(fmt.Sprintf("=== Sheet: %s ===\n", sheet.Name))
		result.WriteString(sheetData)
		result.WriteString("\n")
	}

	if result.Len() == 0 {
		return "", fmt.Errorf("no sheets found in XLSX file")
	}

	return result.String(), nil
}

type Sheet struct {
	Name string
	Path string
}

func parseWorkbook(r *zip.ReadCloser) ([]Sheet, error) {
	var sheets []Sheet

	// Find workbook.xml
	for _, f := range r.File {
		if f.Name == "xl/workbook.xml" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			data, err := io.ReadAll(rc)
			if err != nil {
				return nil, err
			}

			var workbook struct {
				XMLName xml.Name `xml:"workbook"`
				Sheets  struct {
					Sheet []struct {
						Name    string `xml:"name,attr"`
						SheetID string `xml:"sheetId,attr"`
						ID      string `xml:"id,attr"`
					} `xml:"sheet"`
				} `xml:"sheets"`
			}

			if err := xml.Unmarshal(data, &workbook); err != nil {
				return nil, err
			}

			for i, s := range workbook.Sheets.Sheet {
				sheets = append(sheets, Sheet{
					Name: s.Name,
					Path: fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1),
				})
			}

			return sheets, nil
		}
	}

	return nil, fmt.Errorf("workbook.xml not found")
}

func parseSharedStrings(r *zip.ReadCloser) ([]string, error) {
	var sharedStrings []string

	for _, f := range r.File {
		if f.Name == "xl/sharedStrings.xml" {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer rc.Close()

			data, err := io.ReadAll(rc)
			if err != nil {
				return nil, err
			}

			var sst struct {
				XMLName xml.Name `xml:"sst"`
				SI      []struct {
					T string `xml:"t"`
					R []struct {
						T string `xml:"t"`
					} `xml:"r"`
				} `xml:"si"`
			}

			if err := xml.Unmarshal(data, &sst); err != nil {
				return nil, err
			}

			for _, si := range sst.SI {
				if si.T != "" {
					sharedStrings = append(sharedStrings, si.T)
				} else {
					// Rich text - concatenate all text runs
					var text strings.Builder
					for _, r := range si.R {
						text.WriteString(r.T)
					}
					sharedStrings = append(sharedStrings, text.String())
				}
			}

			return sharedStrings, nil
		}
	}

	return nil, fmt.Errorf("sharedStrings.xml not found")
}

func parseSheet(r *zip.ReadCloser, sheetPath string, sharedStrings []string) (string, error) {
	for _, f := range r.File {
		if f.Name == sheetPath {
			rc, err := f.Open()
			if err != nil {
				return "", err
			}
			defer rc.Close()

			data, err := io.ReadAll(rc)
			if err != nil {
				return "", err
			}

			var worksheet struct {
				XMLName   xml.Name `xml:"worksheet"`
				SheetData struct {
					Row []struct {
						R string `xml:"r,attr"`
						C []struct {
							R string `xml:"r,attr"` // Cell reference (e.g., "A1")
							T string `xml:"t,attr"` // Cell type
							V string `xml:"v"`      // Cell value
						} `xml:"c"`
					} `xml:"row"`
				} `xml:"sheetData"`
			}

			if err := xml.Unmarshal(data, &worksheet); err != nil {
				return "", err
			}

			return formatSheetAsCSV(worksheet, sharedStrings), nil
		}
	}

	return "", fmt.Errorf("sheet not found: %s", sheetPath)
}

func formatSheetAsCSV(worksheet interface{}, sharedStrings []string) string {
	type worksheetType struct {
		SheetData struct {
			Row []struct {
				R string
				C []struct {
					R string
					T string
					V string
				}
			}
		}
	}

	ws := worksheet.(struct {
		XMLName   xml.Name
		SheetData struct {
			Row []struct {
				R string `xml:"r,attr"`
				C []struct {
					R string `xml:"r,attr"`
					T string `xml:"t,attr"`
					V string `xml:"v"`
				} `xml:"c"`
			} `xml:"row"`
		}
	})

	var result strings.Builder

	for _, row := range ws.SheetData.Row {
		if len(row.C) == 0 {
			continue
		}

		// Build a map of column positions to values
		cellMap := make(map[int]string)
		maxCol := 0

		for _, cell := range row.C {
			col := getColumnIndex(cell.R)
			if col > maxCol {
				maxCol = col
			}

			value := getCellValue(cell.V, cell.T, sharedStrings)
			cellMap[col] = value
		}

		// Build row with all columns
		var rowValues []string
		for i := 0; i <= maxCol; i++ {
			value := cellMap[i]
			// Escape CSV special characters
			if strings.Contains(value, ",") || strings.Contains(value, "\"") || strings.Contains(value, "\n") {
				value = "\"" + strings.ReplaceAll(value, "\"", "\"\"") + "\""
			}
			rowValues = append(rowValues, value)
		}

		result.WriteString(strings.Join(rowValues, ","))
		result.WriteString("\n")
	}

	return result.String()
}

func getCellValue(v, t string, sharedStrings []string) string {
	switch t {
	case "s": // Shared string
		index, err := strconv.Atoi(v)
		if err != nil || index >= len(sharedStrings) {
			return v
		}
		return sharedStrings[index]
	case "b": // Boolean
		if v == "1" {
			return "TRUE"
		}
		return "FALSE"
	case "e": // Error
		return "#ERROR"
	default:
		return v
	}
}

func getColumnIndex(cellRef string) int {
	// Extract column letter(s) from cell reference (e.g., "A1" -> "A", "AB5" -> "AB")
	col := ""
	for _, ch := range cellRef {
		if ch >= 'A' && ch <= 'Z' {
			col += string(ch)
		} else {
			break
		}
	}

	// Convert column letters to index (A=0, B=1, ..., Z=25, AA=26, etc.)
	index := 0
	for _, ch := range col {
		index = index*26 + int(ch-'A'+1)
	}
	return index - 1
}
