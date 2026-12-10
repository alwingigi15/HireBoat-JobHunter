package resume

// Free, offline résumé tailoring – no AI service needed.
//
// It never invents anything: it only reorders and emphasises what is already in your résumé,
// adds a role-targeted summary line built from your real matching skills, and reports which
// job keywords are missing so YOU can decide to add the ones you genuinely have.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ---------------- Structuring raw résumé text ----------------

var sectionNames = map[string]string{
	"summary": "Summary", "professional summary": "Summary", "profile": "Summary", "profile summary": "Summary",
	"career summary": "Summary", "objective": "Objective", "career objective": "Objective", "about me": "Summary",
	"skills": "Skills", "technical skills": "Skills", "key skills": "Skills", "core skills": "Skills", "skill set": "Skills",
	"core competencies": "Skills", "technologies": "Skills", "tools & technologies": "Skills", "tools and technologies": "Skills",
	"experience": "Experience", "work experience": "Experience", "professional experience": "Experience",
	"employment history": "Experience", "work history": "Experience", "internship": "Internships", "internships": "Internships",
	"projects": "Projects", "academic projects": "Projects", "personal projects": "Projects", "key projects": "Projects",
	"education": "Education", "academic details": "Education", "educational qualification": "Education", "qualifications": "Education",
	"certifications": "Certifications", "certificates": "Certifications", "courses": "Certifications", "training": "Training",
	"achievements": "Achievements", "awards": "Achievements", "accomplishments": "Achievements",
	"languages": "Languages", "interests": "Interests", "hobbies": "Interests", "personal details": "Personal Details",
	"declaration": "Declaration", "publications": "Publications", "extra-curricular activities": "Activities",
	"extracurricular activities": "Activities", "activities": "Activities", "strengths": "Strengths",
}

var bulletRe = regexp.MustCompile(`^\s*([•●▪◦▸►➢➤✓✔❖\-\*–·o])\s+`)

func headingName(line string) (string, bool) {
	l := strings.ToLower(strings.TrimSpace(strings.TrimRight(strings.TrimSpace(line), ":")))
	if n, ok := sectionNames[l]; ok {
		return n, true
	}
	return "", false
}

// Structure converts plain résumé text (as extracted from PDF/DOCX) into HireBoat's light markdown:
// "# Name", "## Section", "- bullet". Text that is already structured is returned unchanged.
func Structure(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.Contains(text, "\n## ") || strings.HasPrefix(text, "# ") {
		return strings.TrimSpace(text)
	}
	var out []string
	nameDone := false
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			continue
		}
		if !nameDone {
			out = append(out, "# "+line)
			nameDone = true
			continue
		}
		if h, ok := headingName(line); ok {
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			out = append(out, "## "+h)
			continue
		}
		if m := bulletRe.FindStringIndex(line); m != nil {
			out = append(out, "- "+strings.TrimSpace(line[m[1]:]))
			continue
		}
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// ---------------- Parsing structured markdown ----------------

type section struct {
	Title string
	Lines []string
}

type doc struct {
	Header   []string // "# Name" + contact lines
	Sections []*section
}

func parse(md string) *doc {
	d := &doc{}
	var cur *section
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "## ") {
			cur = &section{Title: strings.TrimSpace(t[3:])}
			d.Sections = append(d.Sections, cur)
			continue
		}
		if cur == nil {
			d.Header = append(d.Header, line)
		} else {
			cur.Lines = append(cur.Lines, line)
		}
	}
	return d
}

func (d *doc) String() string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(strings.Join(d.Header, "\n")))
	for _, s := range d.Sections {
		b.WriteString("\n\n## " + s.Title + "\n")
		b.WriteString(strings.TrimSpace(strings.Join(s.Lines, "\n")))
	}
	return strings.TrimSpace(b.String()) + "\n"
}

func (d *doc) find(keys ...string) (int, *section) {
	for i, s := range d.Sections {
		t := strings.ToLower(s.Title)
		for _, k := range keys {
			if strings.Contains(t, k) {
				return i, s
			}
		}
	}
	return -1, nil
}

func (d *doc) insert(at int, s *section) {
	if at < 0 || at > len(d.Sections) {
		at = len(d.Sections)
	}
	d.Sections = append(d.Sections[:at], append([]*section{s}, d.Sections[at:]...)...)
}

// ---------------- Job analysis ----------------

var (
	splitRe       = regexp.MustCompile(`\n|•|(?:\.\s+)`)
	requirementRe = regexp.MustCompile(`(?i)\b(experience|required|requirement|must|should|proficien|knowledge|familiar|responsib|you will|ability|strong|hands-on|degree|years|expert|understanding|good at|work with|build|design|develop)`)
	wordRe        = regexp.MustCompile(`[A-Za-z][A-Za-z+#.]{3,}`)
)

var stopWords = map[string]bool{
	"with": true, "that": true, "this": true, "will": true, "have": true, "from": true, "your": true, "about": true,
	"into": true, "work": true, "team": true, "teams": true, "role": true, "candidate": true, "experience": true, "ability": true,
	"strong": true, "good": true, "skills": true, "knowledge": true, "years": true, "year": true, "must": true, "should": true,
	"other": true, "more": true, "such": true, "using": true, "including": true, "least": true, "plus": true, "able": true,
	"they": true, "them": true, "their": true, "what": true, "were": true, "also": true, "well": true, "within": true,
	"company": true, "looking": true, "join": true, "help": true, "across": true, "based": true, "preferred": true,
}

// KeyPoints picks the most important requirement sentences from a job description.
func KeyPoints(jd string, max int) []string {
	type cand struct {
		text  string
		score int
		pos   int
	}
	var cands []cand
	seen := map[string]bool{}
	for i, part := range splitRe.Split(jd, -1) {
		p := strings.TrimSpace(strings.Trim(strings.TrimSpace(part), "-*–·:;"))
		if len(p) < 25 || len(p) > 260 {
			continue
		}
		key := strings.ToLower(p)
		if seen[key] {
			continue
		}
		seen[key] = true
		score := len(DetectSkills(p)) * 2
		if requirementRe.MatchString(p) {
			score += 2
		}
		if strings.ContainsAny(p, "0123456789") && strings.Contains(strings.ToLower(p), "year") {
			score += 2
		}
		if score > 1 {
			cands = append(cands, cand{p, score, i})
		}
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
	if len(cands) > max {
		cands = cands[:max]
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].pos < cands[b].pos })
	out := make([]string, 0, len(cands))
	for _, c := range cands {
		out = append(out, c.text)
	}
	return out
}

// jdWords returns significant lowercase words of the job description (used to rank bullets).
func jdWords(jd string) map[string]int {
	w := map[string]int{}
	for _, m := range wordRe.FindAllString(strings.ToLower(jd), -1) {
		m = strings.TrimRight(m, ".")
		if !stopWords[m] && len(m) > 3 {
			w[m]++
		}
	}
	return w
}

func relevance(line string, jdSkills []string, words map[string]int) int {
	score := 0
	for _, s := range jdSkills {
		if CountSkill(s, line) > 0 {
			score += 5
		}
	}
	seen := map[string]bool{}
	for _, m := range wordRe.FindAllString(strings.ToLower(line), -1) {
		m = strings.TrimRight(m, ".")
		if words[m] > 0 && !seen[m] {
			score++
			seen[m] = true
		}
	}
	return score
}

// ---------------- Tailoring ----------------

type TailorInput struct {
	Resume  string // master résumé (any text; it is structured automatically)
	Title   string
	Company string
	JD      string
	Years   int
}

type TailorOutput struct {
	Markdown  string   `json:"resume_markdown"`
	Changes   []string `json:"changes"`
	Matched   []string `json:"matched"`
	Missing   []string `json:"missing"`
	KeyPoints []string `json:"key_points"`
}

var titleCleanRe = regexp.MustCompile(`\s*[\(\[|–\-/,].*$`)

func cleanTitle(t string) string {
	c := strings.TrimSpace(titleCleanRe.ReplaceAllString(t, ""))
	if len(c) < 3 {
		return strings.TrimSpace(t)
	}
	return c
}

func joinNice(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// Tailor builds a job-specific version of the résumé.
func Tailor(in TailorInput) TailorOutput {
	md := Structure(in.Resume)
	d := parse(md)
	jdText := in.Title + "\n" + in.JD
	jdSkills := OrderedSkills(jdText)
	have := map[string]bool{}
	for _, s := range DetectSkills(md) {
		have[strings.ToLower(s)] = true
	}
	var matched, missing []string
	for _, s := range jdSkills {
		if have[strings.ToLower(s)] {
			matched = append(matched, s)
		} else {
			missing = append(missing, s)
		}
	}
	var changes []string
	role := cleanTitle(in.Title)

	// 1) Targeted summary (first line), keeping the candidate's own summary text after it.
	top := matched
	if len(top) > 4 {
		top = top[:4]
	}
	var summary string
	switch {
	case in.Years > 0 && len(top) > 0:
		summary = fmt.Sprintf("%s with %d+ years of hands-on experience in %s.", role, in.Years, joinNice(top))
	case len(top) > 0:
		summary = fmt.Sprintf("%s with hands-on experience in %s.", role, joinNice(top))
	default:
		summary = fmt.Sprintf("Motivated professional seeking the %s role.", role)
	}
	if in.Company != "" {
		summary += fmt.Sprintf(" Keen to bring these strengths to the team at %s.", in.Company)
	}
	if _, s := d.find("summary", "objective", "profile", "about"); s != nil {
		s.Lines = append([]string{summary}, s.Lines...)
		changes = append(changes, "Added a role-targeted opening line to your Summary.")
	} else {
		d.insert(0, &section{Title: "Summary", Lines: []string{summary}})
		changes = append(changes, "Added a Summary section targeted at this role.")
	}

	// 2) Skills: put the skills this job asks for (that you have) first.
	if len(matched) > 0 {
		keyLine := "- Key skills for this role: " + strings.Join(matched, ", ")
		if _, s := d.find("skill", "competenc", "technolog"); s != nil {
			s.Lines = append([]string{keyLine}, s.Lines...)
		} else {
			i, _ := d.find("summary", "objective", "profile")
			d.insert(i+1, &section{Title: "Skills", Lines: []string{keyLine}})
		}
		changes = append(changes, fmt.Sprintf("Listed the %d skills this job asks for that you already have at the top of Skills.", len(matched)))
	}

	// 3) Experience/Projects: move the most relevant bullet points to the top of each group.
	words := jdWords(in.JD)
	moved := 0
	for _, s := range d.Sections {
		t := strings.ToLower(s.Title)
		if !(strings.Contains(t, "experience") || strings.Contains(t, "project") || strings.Contains(t, "intern")) {
			continue
		}
		for i := 0; i < len(s.Lines); {
			if !strings.HasPrefix(strings.TrimSpace(s.Lines[i]), "- ") {
				i++
				continue
			}
			j := i
			for j < len(s.Lines) && strings.HasPrefix(strings.TrimSpace(s.Lines[j]), "- ") {
				j++
			}
			group := append([]string{}, s.Lines[i:j]...)
			sort.SliceStable(group, func(a, b int) bool {
				return relevance(group[a], jdSkills, words) > relevance(group[b], jdSkills, words)
			})
			for k := range group {
				if group[k] != s.Lines[i+k] {
					moved++
				}
			}
			copy(s.Lines[i:j], group)
			i = j
		}
	}
	if moved > 0 {
		changes = append(changes, "Moved your bullet points that best match the job description to the top of Experience/Projects.")
	}
	if len(missing) > 0 {
		changes = append(changes, "Skills the job mentions that are not in your résumé: "+strings.Join(missing, ", ")+". Add only the ones you really have.")
	}
	if matched == nil {
		matched = []string{}
	}
	if missing == nil {
		missing = []string{}
	}
	return TailorOutput{Markdown: d.String(), Changes: changes, Matched: matched, Missing: missing, KeyPoints: KeyPoints(in.JD, 10)}
}

// Highlights returns up to n Experience/Project bullet points of the résumé that best match the job,
// most relevant first (used to personalise the application email).
func Highlights(md, title, jd string, n int) []string {
	d := parse(md)
	jdSkills := OrderedSkills(title + "\n" + jd)
	words := jdWords(jd)
	type cand struct {
		text  string
		score int
	}
	var cands []cand
	for _, s := range d.Sections {
		t := strings.ToLower(s.Title)
		if !(strings.Contains(t, "experience") || strings.Contains(t, "project") || strings.Contains(t, "intern")) {
			continue
		}
		for _, l := range s.Lines {
			l = strings.TrimSpace(l)
			if !strings.HasPrefix(l, "- ") {
				continue
			}
			text := strings.TrimSpace(strings.TrimPrefix(l, "- "))
			if len(text) < 25 {
				continue
			}
			if sc := relevance(text, jdSkills, words); sc >= 4 { // a skill the job asks for, or several of its words
				cands = append(cands, cand{text, sc})
			}
		}
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
	var out []string
	for _, c := range cands {
		if len(out) == n {
			break
		}
		t := strings.TrimRight(c.text, ". ")
		if r := []rune(t); len(r) > 220 {
			t = strings.TrimSpace(string(r[:217])) + "…"
		}
		out = append(out, t)
	}
	return out
}
