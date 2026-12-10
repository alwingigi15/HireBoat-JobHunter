package resume

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectSkills(t *testing.T) {
	got := DetectSkills("Built REST APIs in Golang and C++, deployed with Docker on AWS. Not JavaScript.")
	want := map[string]bool{"Go": true, "C++": true, "Docker": true, "AWS": true, "REST APIs": true, "JavaScript": true}
	for _, s := range got {
		delete(want, s)
	}
	if len(want) > 0 {
		t.Fatalf("missing skills %v in %v", want, got)
	}
	for _, s := range DetectSkills("Rest of the team uses JavaScript") {
		if s == "Java" || s == "REST APIs" {
			t.Fatalf("false positive %q", s)
		}
	}
}

func TestMatch(t *testing.T) {
	score, matched, missing := Match([]string{"Go", "Docker"}, "Golang Developer", "Go, Docker, Kubernetes", []string{"Golang Developer"})
	if len(matched) != 2 || len(missing) != 1 || score < 0.66 {
		t.Fatalf("score=%v matched=%v missing=%v", score, matched, missing)
	}
}

func TestRenderPDF(t *testing.T) {
	md := "# Jane Doe\njane@example.com | +91 99999 99999 | Bengaluru\n## Summary\nBackend engineer – 4 years of Go.\n## Experience\n### Backend Engineer | Acme | 2021–Present\n- Built **gRPC** services handling 10k rps\n- Cut latency by 40%\n## Skills\n- Languages: Go, Python\n"
	out := filepath.Join(t.TempDir(), "r.pdf")
	if err := RenderPDF(md, out); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(out)
	if len(data) < 500 || string(data[:4]) != "%PDF" {
		t.Fatal("invalid pdf output")
	}
	text, err := ExtractText("r.pdf", data)
	if err != nil || len(text) == 0 {
		t.Fatalf("could not read back generated PDF: %v", err)
	}
}
