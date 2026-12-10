// Package resume extracts text from uploaded résumés, detects skills, scores job matches and renders PDFs.
package resume

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ledongthuc/pdf"
)

// ExtractText returns plain text from a PDF, DOCX, TXT or MD file.
func ExtractText(filename string, data []byte) (string, error) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".pdf":
		return pdfText(data)
	case ".docx":
		return docxText(data)
	case ".txt", ".md":
		return string(data), nil
	default:
		return "", errors.New("unsupported file type: upload PDF, DOCX or TXT")
	}
}

func pdfText(data []byte) (string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}
		rows, err := p.GetTextByRow()
		if err != nil {
			continue
		}
		for _, row := range rows {
			sb.WriteString(joinRow(row.Content))
			sb.WriteString("\n")
		}
	}
	text := strings.TrimSpace(sb.String())
	if text == "" {
		return "", errors.New("could not read text from this PDF (is it a scanned image?) – try DOCX or TXT")
	}
	return text, nil
}

// joinRow rebuilds a line of text from PDF fragments. PDFs often store text as single glyphs or
// word pieces, so a space is only inserted where there is a visible horizontal gap between fragments
// (joining every fragment with a space turns "Golang" into "G o la ng").
func joinRow(frags []pdf.Text) string {
	var sb strings.Builder
	var prevEnd, prevSize float64
	for i, f := range frags {
		if i > 0 {
			size := f.FontSize
			if prevSize > size {
				size = prevSize
			}
			if size <= 0 {
				size = 10
			}
			last, _ := utf8.DecodeLastRuneInString(sb.String())
			first, _ := utf8.DecodeRuneInString(f.S)
			if f.X-prevEnd > size*0.15 && !unicode.IsSpace(last) && !unicode.IsSpace(first) {
				sb.WriteByte(' ')
			}
		}
		sb.WriteString(f.S)
		prevEnd, prevSize = f.X+f.W, f.FontSize
	}
	return sb.String()
}

func docxText(data []byte) (string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", err
	}
	for _, f := range zr.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return "", err
		}
		defer rc.Close()
		dec := xml.NewDecoder(rc)
		var sb strings.Builder
		inText := false
		for {
			tok, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return "", err
			}
			switch t := tok.(type) {
			case xml.StartElement:
				switch t.Name.Local {
				case "t":
					inText = true
				case "tab":
					sb.WriteString("\t")
				case "br":
					sb.WriteString("\n")
				}
			case xml.EndElement:
				switch t.Name.Local {
				case "t":
					inText = false
				case "p":
					sb.WriteString("\n")
				}
			case xml.CharData:
				if inText {
					sb.Write(t)
				}
			}
		}
		return strings.TrimSpace(sb.String()), nil
	}
	return "", errors.New("invalid DOCX file")
}
