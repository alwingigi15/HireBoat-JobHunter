// Text helpers: HTML cleanup, contact extraction (email, phone, LinkedIn), JSON lists.
package utils

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"
)

var (
	tagRe      = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRe    = regexp.MustCompile(`[ \t]+`)
	nlRe       = regexp.MustCompile(`\n\s*\n\s*\n+`)
	emailRe    = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	phoneRe    = regexp.MustCompile(`(\+?\d[\d\s\-()]{8,16}\d)`)
	linkedinRe = regexp.MustCompile(`(?i)(https?://)?(www\.)?linkedin\.com/in/[A-Za-z0-9\-_%]+/?`)
)

// StripHTML turns an HTML job description into readable plain text.
func StripHTML(s string) string {
	s = strings.NewReplacer("<br>", "\n", "<br/>", "\n", "<br />", "\n", "</p>", "\n", "</li>", "\n", "<li>", "• ").Replace(s)
	s = tagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = spaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(nlRe.ReplaceAllString(s, "\n\n"))
}

// ExtractEmail returns the first plausible recruiter/HR email in text (skips no-reply and image names).
func ExtractEmail(s string) string {
	for _, m := range emailRe.FindAllString(s, -1) {
		l := strings.ToLower(m)
		if strings.Contains(l, "noreply") || strings.Contains(l, "no-reply") ||
			strings.HasSuffix(l, ".png") || strings.HasSuffix(l, ".jpg") || strings.HasSuffix(l, ".gif") {
			continue
		}
		return strings.TrimRight(m, ".")
	}
	return ""
}

// ExtractPhone returns the first phone-number-looking string.
func ExtractPhone(s string) string {
	for _, m := range phoneRe.FindAllString(s, -1) {
		digits := 0
		for _, r := range m {
			if r >= '0' && r <= '9' {
				digits++
			}
		}
		if digits >= 10 && digits <= 13 {
			return strings.TrimSpace(m)
		}
	}
	return ""
}

func ExtractLinkedIn(s string) string { return linkedinRe.FindString(s) }

func ToJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

func FromJSONList(s string) []string {
	var out []string
	_ = json.Unmarshal([]byte(s), &out)
	if out == nil {
		out = []string{}
	}
	return out
}

func SplitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
