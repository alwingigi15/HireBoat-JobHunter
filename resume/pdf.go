package resume

import (
	"regexp"
	"strings"

	"github.com/go-pdf/fpdf"
)

var yearLineRe = regexp.MustCompile(`\b(19|20)\d{2}\b|\bpresent\b|\bcurrent\b`)

// RenderPDF writes a classic, black-and-white, ATS-friendly PDF from a lightweight markdown résumé:
//
//	# Full Name            -> name header
//	contact line(s)        -> small centred lines right after the name
//	## Section             -> section heading with a thin rule
//	### Role | Company     -> bold sub-heading (lines with dates in Experience/Projects/Education are bolded too)
//	- bullet               -> bullet point
//	anything else          -> paragraph text
//
// Single column, real selectable text and standard headings, so ATS software can read it.
func RenderPDF(markdown, outPath string) error {
	const margin = 18.0
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, 15, margin)
	pdf.SetAutoPageBreak(true, 15)
	pdf.SetTitle("Résumé", true)
	pdf.AddPage()
	pdf.SetTextColor(0, 0, 0)
	pdf.SetDrawColor(0, 0, 0)
	tr := pdf.UnicodeTranslatorFromDescriptor("") // cp1252 – covers common Western characters
	clean := func(s string) string {
		s = strings.NewReplacer("**", "", "__", "", "`", "", "—", "-", "’", "'", "“", "\"", "”", "\"").Replace(s)
		return tr(s)
	}

	afterName := false
	section := ""
	for _, raw := range strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "":
			afterName = false
			pdf.Ln(1.2)
		case strings.HasPrefix(line, "# "):
			pdf.SetFont("Times", "B", 22)
			pdf.CellFormat(0, 10, clean(strings.ToUpper(line[2:])), "", 1, "C", false, 0, "")
			afterName = true
		case afterName && !strings.HasPrefix(line, "#"):
			pdf.SetFont("Times", "", 10.5)
			pdf.SetTextColor(40, 40, 40)
			pdf.MultiCell(0, 5, clean(line), "", "C", false)
			pdf.SetTextColor(0, 0, 0)
		case strings.HasPrefix(line, "## "):
			afterName = false
			section = strings.ToLower(line[3:])
			pdf.Ln(2.5)
			pdf.SetFont("Times", "B", 12)
			pdf.CellFormat(0, 6.5, clean(strings.ToUpper(line[3:])), "", 1, "L", false, 0, "")
			x, y := pdf.GetXY()
			pdf.SetLineWidth(0.35)
			pdf.Line(x, y, 210-margin, y)
			pdf.Ln(1.8)
		case strings.HasPrefix(line, "### "):
			pdf.Ln(0.8)
			pdf.SetFont("Times", "B", 11)
			pdf.MultiCell(0, 5.5, clean(line[4:]), "", "L", false)
		case strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") || strings.HasPrefix(line, "• "):
			pdf.SetFont("Times", "", 11)
			pdf.SetX(margin + 3)
			pdf.CellFormat(4.5, 5.2, tr("•"), "", 0, "L", false, 0, "")
			pdf.MultiCell(0, 5.2, clean(strings.TrimSpace(line[2:])), "", "L", false)
		case isRoleLine(section, line):
			// e.g. "Software Engineer, Zoho Corp (2021 - Present)"
			pdf.Ln(0.8)
			pdf.SetFont("Times", "B", 11)
			pdf.MultiCell(0, 5.5, clean(line), "", "L", false)
		default:
			pdf.SetFont("Times", "", 11)
			pdf.MultiCell(0, 5.2, clean(line), "", "L", false)
		}
	}
	return pdf.OutputFileAndClose(outPath)
}

func isRoleLine(section, line string) bool {
	if len(line) > 140 {
		return false
	}
	for _, s := range []string{"experience", "project", "intern", "education", "employment"} {
		if strings.Contains(section, s) {
			return yearLineRe.MatchString(strings.ToLower(line))
		}
	}
	return false
}
