package contacts

import (
	"reflect"
	"testing"
)

func TestDomainMatchesCompany(t *testing.T) {
	for _, c := range []struct {
		host, company string
		want          bool
	}{
		{"acme.com", "Acme Technologies Pvt Ltd", true},
		{"careers.acme.co.in", "Acme", true},
		{"pradeepitconsulting.com", "PradeepIT Consulting Services Pvt Ltd", true},
		{"tcs.com", "Tata Consultancy Services", true},
		{"greenhouse.io", "Acme", false},
		{"randomsite.com", "Acme", false},
	} {
		if got := domainMatchesCompany(c.host, c.company); got != c.want {
			t.Errorf("domainMatchesCompany(%q, %q) = %v, want %v", c.host, c.company, got, c.want)
		}
	}
}

func TestRootDomain(t *testing.T) {
	for in, want := range map[string]string{"careers.acme.co.in": "acme.co.in", "jobs.acme.com": "acme.com", "acme.io": "acme.io"} {
		if got := rootDomain(in); got != want {
			t.Errorf("rootDomain(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClassify(t *testing.T) {
	for addr, want := range map[string]string{
		"hr@acme.com": "hr", "careers@acme.com": "hr", "talent.acquisition@acme.com": "hr", "recruitment@acme.in": "hr",
		"info@acme.com": "general", "contact@acme.com": "general", "priya.sharma@acme.com": "person",
		"noreply@acme.com": "", "privacy@acme.com": "", "you@example.com": "", "logo@2x.png": "",
	} {
		got, ok := classify(addr)
		if !ok {
			got = ""
		}
		if got != want {
			t.Errorf("classify(%q) = %q, want %q", addr, got, want)
		}
	}
}

func TestCandidateSites(t *testing.T) {
	got := candidateSites(Input{
		Company:     "Acme Technologies",
		JobURL:      "https://jobs.lever.co/acme/123",
		Description: "Send your CV to hiring@acmetech.io or visit https://www.acme.com/careers. Questions: someone@gmail.com",
	})
	want := []string{"acmetech.io", "acme.com"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("candidateSites = %v, want %v", got, want)
	}
}

func TestFromPostAndLinkedIn(t *testing.T) {
	desc := "Apply: hr [at] acme [dot] com or careers@acme.com. Follow us https://in.linkedin.com/company/acme-technologies/about"
	emails := FromPost("", desc)
	if len(emails) != 2 || emails[0].Kind != "hr" {
		t.Errorf("FromPost = %+v", emails)
	}
	if got := linkedInFor(desc, "Acme Technologies"); got != "https://www.linkedin.com/company/acme-technologies/" {
		t.Errorf("linkedInFor = %q", got)
	}
}
