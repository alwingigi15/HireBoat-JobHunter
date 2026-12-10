package resume

import (
	"strings"
	"testing"
)

const rawResume = `Jane Doe
jane@example.com | +91 98765 43210
PROFESSIONAL SUMMARY
Backend developer who enjoys building reliable systems.
Technical Skills
• Go, Python, PostgreSQL, Docker, Git
Work Experience
Backend Engineer, Acme (2021 - Present)
• Wrote internal documentation and onboarding guides
• Built gRPC microservices in Go handling 10k requests per second
• Deployed services on Kubernetes with Docker and CI/CD pipelines
Education
B.Tech Computer Science, 2021`

const jd = `We are looking for a Golang Developer.
Requirements:
- 3+ years of experience building microservices in Go
- Strong knowledge of Kubernetes and Docker
- Experience with Kafka and AWS is a plus
- Good communication skills`

func TestStructure(t *testing.T) {
	md := Structure(rawResume)
	for _, want := range []string{"# Jane Doe", "## Summary", "## Skills", "## Experience", "## Education", "- Built gRPC"} {
		if !strings.Contains(md, want) {
			t.Errorf("structured résumé missing %q:\n%s", want, md)
		}
	}
	if Structure(md) != md {
		t.Error("Structure should leave already structured text unchanged")
	}
}

func TestTailor(t *testing.T) {
	out := Tailor(TailorInput{Resume: rawResume, Title: "Golang Developer (Remote)", Company: "Initech", JD: jd, Years: 3})
	if !strings.Contains(out.Markdown, "Golang Developer with 3+ years") || !strings.Contains(out.Markdown, "Initech") {
		t.Errorf("summary not targeted:\n%s", out.Markdown)
	}
	if !strings.Contains(out.Markdown, "- Key skills for this role: Go") {
		t.Errorf("key skills line missing:\n%s", out.Markdown)
	}
	// The most relevant bullet (Go microservices) must now come before the documentation bullet.
	if strings.Index(out.Markdown, "Built gRPC") > strings.Index(out.Markdown, "Wrote internal documentation") {
		t.Errorf("bullets not reordered by relevance:\n%s", out.Markdown)
	}
	missing := strings.Join(out.Missing, ",")
	if !strings.Contains(missing, "Kafka") || !strings.Contains(missing, "AWS") {
		t.Errorf("expected Kafka and AWS as missing, got %v", out.Missing)
	}
	// Never invent: missing skills must not be added to the résumé automatically.
	if strings.Contains(out.Markdown, "Kafka") {
		t.Error("tailoring must not add skills the candidate does not have")
	}
	if len(out.KeyPoints) == 0 {
		t.Error("expected key points from the job description")
	}
}

func TestExperienceFit(t *testing.T) {
	cases := []struct {
		years int
		title string
		jd    string
		fit   bool
		req   int
	}{
		{2, "Golang Developer", "We need 1-3 years of experience with Go.", true, 1},
		{2, "Golang Developer", "Minimum 5+ years of experience in backend development.", false, 5},
		{2, "Senior DevOps Engineer", "Kubernetes, Terraform.", false, 0},
		{2, "DevOps Engineer", "Our 25 year old company… 2+ yrs experience with Docker.", true, 2},
		{6, "Senior Golang Developer", "5+ years experience", true, 5},
	}
	for _, c := range cases {
		fit, req := ExperienceFit(c.years, c.title, c.jd)
		if fit != c.fit || req != c.req {
			t.Errorf("%q / %q: got fit=%v req=%d, want fit=%v req=%d", c.title, c.jd, fit, req, c.fit, c.req)
		}
	}
}

func TestSuggestTitlesDevOps(t *testing.T) {
	got := SuggestTitles([]string{"Go", "Docker", "Kubernetes", "CI/CD", "Terraform", "PostgreSQL"})
	s := strings.Join(got, ",")
	if !strings.Contains(s, "DevOps Engineer") || !strings.Contains(s, "Golang Developer") {
		t.Fatalf("expected DevOps and Golang titles, got %v", got)
	}
}

func TestHighlights(t *testing.T) {
	md := Structure(rawResume)
	h := Highlights(md, "Golang Developer", jd, 3)
	if len(h) != 2 || !strings.Contains(h[0], "gRPC microservices") && !strings.Contains(h[0], "Kubernetes") {
		t.Fatalf("Highlights = %q", h)
	}
	for _, l := range h {
		if strings.Contains(l, "documentation") {
			t.Errorf("irrelevant bullet in highlights: %q", l)
		}
	}
	// Editing the résumé changes the highlights (and so the email).
	edited := strings.Replace(md, "- Wrote internal documentation and onboarding guides", "- Built Kafka event pipelines on AWS for order processing", 1)
	if h2 := Highlights(edited, "Golang Developer", jd, 3); len(h2) != 3 {
		t.Errorf("after edit Highlights = %q, want the new Kafka/AWS bullet included", h2)
	}
}
