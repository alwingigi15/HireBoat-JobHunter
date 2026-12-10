package resume

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	yearsRe  = regexp.MustCompile(`(?i)(\d{1,2})\s*(?:\+|plus)?\s*(?:(?:-|–|to)\s*\d{1,2}\s*\+?)?\s*(?:years?|yrs?)`)
	seniorRe = regexp.MustCompile(`(?i)\b(senior|sr\.?|lead|principal|staff|architect|head|manager|director|vp)\b`)
)

// RequiredYears returns the minimum years of experience a job description asks for (0 = not stated).
// Only numbers near the word "experience" count, so "a 20 year old company" is ignored.
func RequiredYears(jd string) int {
	min := 0
	for _, m := range yearsRe.FindAllStringSubmatchIndex(jd, -1) {
		n, _ := strconv.Atoi(jd[m[2]:m[3]])
		if n <= 0 || n > 20 {
			continue
		}
		start, end := m[0]-40, m[1]+40
		if start < 0 {
			start = 0
		}
		if end > len(jd) {
			end = len(jd)
		}
		ctx := strings.ToLower(jd[start:end])
		if !strings.Contains(ctx, "experience") && !strings.Contains(ctx, "exp") {
			continue
		}
		if min == 0 || n < min {
			min = n
		}
	}
	return min
}

// IsSeniorTitle reports whether a job title is a senior/lead/manager position.
func IsSeniorTitle(title string) bool { return seniorRe.MatchString(title) }

// ExperienceFit reports whether a job suits someone with `years` of experience.
// Jobs asking for more than years+2 (e.g. 5+ years when you have 2) and senior/lead titles
// (when you have less than 4 years) are not a fit.
func ExperienceFit(years int, title, jd string) (fit bool, required int) {
	required = RequiredYears(jd)
	if years <= 0 {
		return true, required
	}
	if required > years+2 {
		return false, required
	}
	if years < 4 && IsSeniorTitle(title) {
		return false, required
	}
	return true, required
}
