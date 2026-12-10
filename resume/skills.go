package resume

import (
	"regexp"
	"sort"
	"strings"
)

// skillAliases maps a canonical skill name to the spellings we look for in text.
// Extend this list freely – it drives the free, offline matcher used on every job.
var skillAliases = map[string][]string{
	// Languages
	"Go":     {"golang", "go lang", "go developer", "go engineer", "go programming"},
	"Python": {"python"}, "Java": {"java"}, "JavaScript": {"javascript", "js", "es6"},
	"TypeScript": {"typescript"}, "C": {"c programming", "embedded c"}, "C++": {"c++", "cpp"},
	"C#": {"c#", "csharp", ".net", "dotnet", "asp.net"}, "Rust": {"rust"}, "Kotlin": {"kotlin"},
	"Swift": {"swift"}, "PHP": {"php", "laravel"}, "Ruby": {"ruby", "rails"}, "Scala": {"scala"},
	"Dart": {"dart"}, "R": {"r programming", "rstudio"}, "Bash": {"bash", "shell scripting"},
	"SQL": {"sql"},
	// Frontend
	"React": {"react", "reactjs", "react.js"}, "Angular": {"angular"}, "Vue": {"vue", "vuejs", "vue.js"},
	"Next.js": {"next.js", "nextjs"}, "Redux": {"redux"}, "HTML": {"html", "html5"}, "CSS": {"css", "css3", "scss", "sass"},
	"Tailwind": {"tailwind"}, "Flutter": {"flutter"}, "React Native": {"react native"},
	// Backend & frameworks
	"Node.js": {"node.js", "nodejs", "node js", "express"}, "Spring Boot": {"spring boot", "spring"},
	"Django": {"django"}, "Flask": {"flask"}, "FastAPI": {"fastapi"}, "Gin": {"gin framework", "gin-gonic", "gin"},
	"gRPC": {"grpc"}, "REST APIs": {"rest api", "restful", "rest apis"}, "GraphQL": {"graphql"},
	"Microservices": {"microservices", "microservice"},
	// Data
	"PostgreSQL": {"postgresql", "postgres"}, "MySQL": {"mysql"}, "MongoDB": {"mongodb", "mongo"},
	"Redis": {"redis"}, "Elasticsearch": {"elasticsearch", "elastic search"}, "Kafka": {"kafka"},
	"RabbitMQ": {"rabbitmq"}, "Cassandra": {"cassandra"}, "DynamoDB": {"dynamodb"}, "SQLite": {"sqlite"},
	"Spark": {"spark", "pyspark"}, "Hadoop": {"hadoop"}, "Airflow": {"airflow"}, "Snowflake": {"snowflake"},
	"Power BI": {"power bi"}, "Tableau": {"tableau"}, "Excel": {"excel"},
	// Cloud / DevOps
	"AWS": {"aws", "amazon web services", "ec2", "s3", "lambda"}, "Azure": {"azure"}, "GCP": {"gcp", "google cloud"},
	"Docker": {"docker"}, "Kubernetes": {"kubernetes", "k8s"}, "Terraform": {"terraform"},
	"Ansible": {"ansible"}, "Jenkins": {"jenkins"}, "CI/CD": {"ci/cd", "ci cd", "github actions", "gitlab ci"},
	"Linux": {"linux", "unix"}, "Git": {"git", "github", "gitlab"}, "Prometheus": {"prometheus"}, "Grafana": {"grafana"},
	"Nginx": {"nginx"},
	// AI / ML
	"Machine Learning": {"machine learning", "ml"}, "Deep Learning": {"deep learning"},
	"TensorFlow": {"tensorflow"}, "PyTorch": {"pytorch"}, "NLP": {"nlp", "natural language processing"},
	"LLMs": {"llm", "llms", "large language model", "generative ai", "genai"}, "Pandas": {"pandas"}, "NumPy": {"numpy"},
	"Data Analysis": {"data analysis", "data analytics"},
	// Testing & practice
	"Unit Testing": {"unit testing", "unit tests", "tdd", "jest", "pytest", "junit"}, "Selenium": {"selenium"},
	"Agile": {"agile", "scrum"}, "System Design": {"system design", "distributed systems"},
	"Data Structures": {"data structures", "algorithms", "dsa"}, "OOP": {"oop", "object oriented"},
	"Jira": {"jira"}, "Figma": {"figma"},
	"DevOps": {"devops", "dev ops", "sre", "site reliability"}, "Helm": {"helm"}, "ArgoCD": {"argocd", "argo cd"},
}

var aliasRes = func() map[string][]*regexp.Regexp {
	m := map[string][]*regexp.Regexp{}
	for skill, aliases := range skillAliases {
		for _, a := range aliases {
			// word-ish boundary that also works for tokens like c++, c#, .net, ci/cd
			m[skill] = append(m[skill], regexp.MustCompile(`(?i)(^|[^a-z0-9+#])`+regexp.QuoteMeta(a)+`($|[^a-z0-9+#])`))
		}
	}
	// "Go" is usually written as a bare word. Match it case-sensitively as its own word
	// (so "go to", "Go-to-market" or "Google" don't count).
	m["Go"] = append(m["Go"], regexp.MustCompile(`(^|[^A-Za-z0-9])Go($|[^A-Za-z0-9\-'])`))
	return m
}()

// DetectSkills returns the canonical skills mentioned in text (sorted).
func DetectSkills(text string) []string {
	var out []string
	for skill, res := range aliasRes {
		for _, re := range res {
			if re.MatchString(text) {
				out = append(out, skill)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

// MergeSkills unions two skill lists case-insensitively.
func MergeSkills(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string{}, a...), b...) {
		k := strings.ToLower(strings.TrimSpace(s))
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, strings.TrimSpace(s))
	}
	sort.Strings(out)
	return out
}

// Match scores how well a job fits the résumé skills.
// score = matched / required skills found in the job (plus a small bonus when the title matches a target role).
func Match(resumeSkills []string, jobTitle, jobText string, targetTitles []string) (score float64, matched, missing []string) {
	have := map[string]bool{}
	for _, s := range resumeSkills {
		have[strings.ToLower(s)] = true
	}
	jobSkills := DetectSkills(jobTitle + "\n" + jobText)
	for _, s := range jobSkills {
		if have[strings.ToLower(s)] {
			matched = append(matched, s)
		} else {
			missing = append(missing, s)
		}
	}
	if len(jobSkills) > 0 {
		score = float64(len(matched)) / float64(len(jobSkills))
	} else {
		score = 0.3 // job text has no recognisable skills – keep it neutral
	}
	lt := strings.ToLower(jobTitle)
	for _, t := range targetTitles {
		for _, w := range strings.Fields(strings.ToLower(t)) {
			if len(w) > 3 && strings.Contains(lt, w) {
				score += 0.1
				goto done
			}
		}
	}
done:
	if score > 1 {
		score = 1
	}
	if matched == nil {
		matched = []string{}
	}
	if missing == nil {
		missing = []string{}
	}
	return score, matched, missing
}

// CountSkill counts how often a canonical skill (any alias) appears in text.
func CountSkill(skill, text string) int {
	n := 0
	for _, re := range aliasRes[skill] {
		n += len(re.FindAllStringIndex(text, -1))
	}
	return n
}

// OrderedSkills returns skills found in text, most-mentioned first.
func OrderedSkills(text string) []string {
	skills := DetectSkills(text)
	counts := map[string]int{}
	for _, s := range skills {
		counts[s] = CountSkill(s, text)
	}
	sort.SliceStable(skills, func(a, b int) bool { return counts[skills[a]] > counts[skills[b]] })
	return skills
}

// SkillAliases returns the lowercase spellings used to detect a skill (for the browser-side keyword meter).
func SkillAliases(skill string) []string {
	if a, ok := skillAliases[skill]; ok {
		return a
	}
	return []string{strings.ToLower(skill)}
}

// SuggestTitles proposes job titles to search for, based on the résumé skills (strongest areas first).
func SuggestTitles(skills []string) []string {
	have := map[string]bool{}
	for _, s := range skills {
		have[s] = true
	}
	count := func(list ...string) int {
		n := 0
		for _, s := range list {
			if have[s] {
				n++
			}
		}
		return n
	}
	type cand struct {
		title string
		score int
	}
	// Each role needs a "core" skill (or enough related skills) to be suggested.
	rules := []struct {
		title string
		core  []string
		extra []string
		min   int
	}{
		{"DevOps Engineer", []string{"Kubernetes", "Terraform", "CI/CD", "DevOps", "Ansible", "Jenkins"}, []string{"Docker", "AWS", "Azure", "GCP", "Linux", "Bash", "Helm", "Prometheus", "Grafana"}, 2},
		{"Golang Developer", []string{"Go"}, []string{"gRPC", "Microservices", "REST APIs", "PostgreSQL", "Redis", "Docker"}, 1},
		{"Java Developer", []string{"Java", "Spring Boot"}, []string{"Microservices", "SQL"}, 1},
		{"Python Developer", []string{"Python", "Django", "Flask", "FastAPI"}, []string{"SQL", "REST APIs"}, 1},
		{"Node.js Developer", []string{"Node.js"}, []string{"JavaScript", "TypeScript", "MongoDB"}, 1},
		{"React Developer", []string{"React", "Next.js"}, []string{"JavaScript", "TypeScript", "Redux", "HTML", "CSS"}, 1},
		{"Angular Developer", []string{"Angular"}, []string{"TypeScript"}, 1},
		{".NET Developer", []string{"C#"}, []string{"SQL", "Azure"}, 1},
		{"PHP Developer", []string{"PHP"}, []string{"MySQL"}, 1},
		{"Flutter Developer", []string{"Flutter", "Dart"}, nil, 1},
		{"Android Developer", []string{"Kotlin"}, nil, 1},
		{"iOS Developer", []string{"Swift"}, nil, 1},
		{"Machine Learning Engineer", []string{"Machine Learning", "Deep Learning", "TensorFlow", "PyTorch"}, []string{"Python", "NLP", "LLMs"}, 1},
		{"Data Analyst", []string{"Data Analysis", "Power BI", "Tableau"}, []string{"SQL", "Excel", "Python", "Pandas"}, 1},
		{"QA Automation Engineer", []string{"Selenium"}, []string{"Unit Testing", "Java", "Python"}, 1},
		{"Cloud Engineer", []string{"AWS", "Azure", "GCP"}, []string{"Terraform", "Linux", "Docker"}, 2},
		{"UI/UX Designer", []string{"Figma"}, nil, 1},
	}
	var cands []cand
	for _, r := range rules {
		core := count(r.core...)
		if core < 1 || core+count(r.extra...) < r.min {
			continue
		}
		cands = append(cands, cand{r.title, core*3 + count(r.extra...)})
	}
	sort.SliceStable(cands, func(a, b int) bool { return cands[a].score > cands[b].score })
	var out []string
	for _, c := range cands {
		out = append(out, c.title)
		if len(out) == 4 {
			break
		}
	}
	if (have["Go"] || have["Java"] || have["Node.js"] || have["Python"]) && len(out) < 4 {
		out = append(out, "Backend Developer")
	}
	if len(out) == 0 {
		out = []string{"Software Developer"}
	}
	return out
}
