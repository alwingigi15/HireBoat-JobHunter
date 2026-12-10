package interview

import (
	"fmt"
	"regexp"
	"strings"

	"hireboat/resume"
)

type Prep struct {
	CompanyOverview string   `json:"company_overview"`
	PreferredSkills []string `json:"preferred_skills"`
	SkillGaps       []string `json:"skill_gaps"`
	Questions       []QA     `json:"questions"`
	Tips            []string `json:"tips"`
}

var seniorRe = regexp.MustCompile(`(?i)\b(senior|sr\.?|lead|principal|architect|staff|manager)\b|system design|scalab|distributed|high[- ]availability`)

// Build creates an interview preparation pack for one job from the question bank.
func Build(company, title, jd string, resumeSkills []string) Prep {
	jobSkills := resume.OrderedSkills(title + "\n" + jd)
	have := map[string]bool{}
	for _, s := range resumeSkills {
		have[strings.ToLower(s)] = true
	}

	var gaps []string
	for _, s := range jobSkills {
		if !have[strings.ToLower(s)] {
			gaps = append(gaps, fmt.Sprintf("%s: not in your résumé. Revise the basics and be honest about your level if asked.", s))
		}
	}

	var qs []QA
	added := map[string]bool{}
	add := func(x QA) {
		if !added[x.Question] {
			added[x.Question] = true
			qs = append(qs, x)
		}
	}
	// Technical questions for the job's skills, most-mentioned skills first (max 3 per skill, 10 skills).
	n := 0
	for _, s := range jobSkills {
		bank, ok := skillBank[s]
		if !ok {
			continue
		}
		for i, x := range bank {
			if i == 3 {
				break
			}
			add(x)
		}
		if n++; n == 10 {
			break
		}
	}
	if seniorRe.MatchString(title + " " + jd) {
		for _, x := range skillBank["System Design"] {
			add(x)
		}
	}
	if len(qs) < 4 { // little recognisable tech in the JD – add fundamentals
		for _, s := range []string{"Data Structures", "OOP", "SQL"} {
			for _, x := range skillBank[s] {
				add(x)
			}
		}
	}

	role := strings.TrimSpace(title)
	top := jobSkills
	if len(top) > 3 {
		top = top[:3]
	}
	focus := "the responsibilities in the job description"
	if len(top) > 0 {
		focus = strings.Join(top, ", ")
	}
	companyQs := []QA{
		q("Role/Company-specific", "Easy", fmt.Sprintf("Why do you want to work at %s?", company), fmt.Sprintf("Research %s first (website, products, recent news, LinkedIn page, Glassdoor reviews). Answer with 1) something specific you admire about the company or its product, 2) how the %s role matches your skills in %s, and 3) what you want to learn or contribute there.", company, role, focus)),
		q("Role/Company-specific", "Medium", fmt.Sprintf("Why are you a good fit for this %s role?", role), fmt.Sprintf("Map 3 key requirements from the job description to your experience, e.g. '%s'. For each, give one concrete example from your résumé with a result.", focus)),
		q("Role/Company-specific", "Medium", "Walk me through a project on your résumé that is most relevant to this role.", fmt.Sprintf("Choose the project that uses %s. Explain the problem, the architecture/tools, your specific contribution, challenges you solved, and the measurable result. Be ready for deep follow-up questions.", focus)),
	}
	for _, x := range companyQs {
		add(x)
	}
	for _, x := range behavioral {
		add(x)
	}
	for _, x := range hr {
		add(x)
	}

	overview := fmt.Sprintf("%s is hiring a %s. Based on the job description, the most important skills are: %s. "+
		"This overview is generated from the job post only, so spend 15 minutes on the company website, recent news and their LinkedIn page before the interview.",
		company, role, strings.Join(firstN(jobSkills, 6), ", "))
	if len(jobSkills) == 0 {
		overview = fmt.Sprintf("%s is hiring a %s. Read the job description carefully and research the company website, recent news and LinkedIn page before the interview.", company, role)
	}

	tips := []string{
		"Re-read the job description and prepare one concrete example from your experience for each key requirement.",
		"Prepare your 90-second 'Tell me about yourself' and practise it out loud.",
		"Use the STAR method (Situation, Task, Action, Result) for behavioral questions, with numbers where possible.",
		"Prepare 2–3 thoughtful questions to ask the interviewer.",
	}
	if len(jobSkills) > 0 {
		tips = append([]string{"Revise these first, since the job description emphasises them: " + strings.Join(firstN(jobSkills, 5), ", ") + "."}, tips...)
	}
	if len(gaps) > 0 {
		tips = append(tips, "For skills you haven't used yet, say how you would learn them quickly and mention any related experience.")
	}
	if jobSkills == nil {
		jobSkills = []string{}
	}
	if gaps == nil {
		gaps = []string{}
	}
	return Prep{CompanyOverview: overview, PreferredSkills: jobSkills, SkillGaps: gaps, Questions: qs, Tips: tips}
}

func firstN(s []string, n int) []string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
