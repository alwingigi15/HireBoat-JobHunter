// Package jobsources fetches job postings from free job-search APIs.
//
// LinkedIn, Naukri, Indeed and Glassdoor do not offer public job-search APIs and their Terms of
// Service forbid scraping, so HireBoat uses these free sources instead:
//   - JSearch (RapidAPI, free Basic plan, key needed): Google-for-Jobs index, which includes
//     listings from LinkedIn, Naukri, Indeed, Glassdoor and company career pages.
//   - Adzuna (free key): large index with good coverage for India ("in"), UK, US, EU…
//   - Himalayas (free, no key): remote jobs filtered to those open to candidates in your country.
//   - Remotive (free, no key): remote jobs.
//   - Jobicy (free, no key): remote jobs.
package jobsources

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"hireboat/utils"
)

type Posting struct {
	Source      string
	ExternalID  string
	Title       string
	Company     string
	Location    string
	Description string
	URL         string
	ApplyEmail  string
	PostedAt    string
	// Company details, when the source provides them (JSearch does).
	CompanyWebsite  string
	CompanyLinkedIn string
}

type Source interface {
	Name() string
	Remote() bool // remote-only boards are queried once per keyword, not per location
	Search(ctx context.Context, query, location string) ([]Posting, error)
}

var httpClient = &http.Client{Timeout: 45 * time.Second}

func getJSON(ctx context.Context, u string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "HireBoat/1.0 (personal job search)")
	req.Header.Set("Accept", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// ---------------- helpers ----------------

var genericWords = map[string]bool{
	"developer": true, "engineer": true, "senior": true, "junior": true, "sr": true, "jr": true, "lead": true,
	"software": true, "programmer": true, "specialist": true, "associate": true, "trainee": true, "fresher": true,
	"i": true, "ii": true, "iii": true, "-": true, "/": true, "&": true, "and": true,
}

var keywordFix = map[string]string{"golang": "golang", "go": "golang", "reactjs": "react", "nodejs": "node"}

// Keyword turns a job title into the short keyword that remote job boards search best with.
// "Golang Developer" → "golang", "DevOps Engineer" → "devops", "Data Analyst" → "data analyst".
// (Remote boards return unrelated jobs for long phrases like "Golang Developer".)
func Keyword(title string) string {
	var kept []string
	for _, w := range strings.Fields(strings.ToLower(title)) {
		w = strings.Trim(w, ".,()")
		if genericWords[w] || w == "" {
			continue
		}
		if f, ok := keywordFix[w]; ok {
			w = f
		}
		kept = append(kept, w)
	}
	if len(kept) == 0 {
		return strings.ToLower(strings.TrimSpace(title))
	}
	return strings.Join(kept, " ")
}

// openTo reports whether a remote job's location restriction allows candidates from country.
func openTo(restriction, country string) bool {
	r := strings.ToLower(restriction)
	if strings.TrimSpace(r) == "" {
		return true
	}
	c := strings.ToLower(country)
	if c != "" && strings.Contains(r, c) {
		return true
	}
	for _, w := range []string{"worldwide", "anywhere", "global", "remote", "international"} {
		if strings.Contains(r, w) && !strings.Contains(r, " only") {
			return true
		}
	}
	if c == "india" {
		for _, w := range []string{"apac", "asia", "south asia", "ist", "india"} {
			if regexp.MustCompile(`\b` + w + `\b`).MatchString(r) {
				return true
			}
		}
	}
	return false
}

// ---------------- JSearch (LinkedIn, Naukri, Indeed, Glassdoor via Google for Jobs) ----------------

type JSearch struct{ Key, Country string }

func (JSearch) Name() string { return "JSearch" }
func (JSearch) Remote() bool { return false }

func (s JSearch) Search(ctx context.Context, query, location string) ([]Posting, error) {
	q := query
	if location != "" {
		q += " in " + location
	}
	v := url.Values{"query": {q}, "page": {"1"}, "num_pages": {"1"}, "date_posted": {"week"}}
	if s.Country != "" {
		v.Set("country", s.Country)
	}
	if strings.EqualFold(location, "remote") {
		v.Set("work_from_home", "true")
	}
	var res struct {
		Data []struct {
			JobID        string `json:"job_id"`
			EmployerName string `json:"employer_name"`
			JobTitle     string `json:"job_title"`
			Description  string `json:"job_description"`
			City         string `json:"job_city"`
			State        string `json:"job_state"`
			Country      string `json:"job_country"`
			IsRemote     bool   `json:"job_is_remote"`
			ApplyLink    string `json:"job_apply_link"`
			Publisher    string `json:"job_publisher"`
			PostedAtUTC  string `json:"job_posted_at_datetime_utc"`
			Website      string `json:"employer_website"`
			LinkedIn     string `json:"employer_linkedin"`
		} `json:"data"`
	}
	err := getJSON(ctx, "https://jsearch.p.rapidapi.com/search?"+v.Encode(),
		map[string]string{"X-RapidAPI-Key": s.Key, "X-RapidAPI-Host": "jsearch.p.rapidapi.com"}, &res)
	if err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(res.Data))
	for _, d := range res.Data {
		country := d.Country
		if strings.EqualFold(country, "IN") {
			country = "India"
		}
		loc := strings.Trim(strings.Join([]string{d.City, d.State, country}, ", "), ", ")
		if d.IsRemote {
			loc = strings.TrimSpace(loc + " (Remote)")
		}
		out = append(out, Posting{
			Source: normalizePublisher(d.Publisher), ExternalID: d.JobID, Title: d.JobTitle, Company: d.EmployerName, Location: loc,
			Description: d.Description, URL: d.ApplyLink, ApplyEmail: utils.ExtractEmail(d.Description), PostedAt: d.PostedAtUTC,
			CompanyWebsite: d.Website, CompanyLinkedIn: d.LinkedIn,
		})
	}
	return out, nil
}

func normalizePublisher(p string) string {
	l := strings.ToLower(p)
	switch {
	case strings.Contains(l, "linkedin"):
		return "LinkedIn"
	case strings.Contains(l, "naukri"):
		return "Naukri"
	case strings.Contains(l, "indeed"):
		return "Indeed"
	case strings.Contains(l, "glassdoor"):
		return "Glassdoor"
	case p == "":
		return "JSearch"
	}
	return p
}

// ---------------- Adzuna ----------------

type Adzuna struct{ AppID, AppKey, Country string }

func (Adzuna) Name() string { return "Adzuna" }
func (Adzuna) Remote() bool { return false }

func (s Adzuna) Search(ctx context.Context, query, location string) ([]Posting, error) {
	v := url.Values{
		"app_id": {s.AppID}, "app_key": {s.AppKey}, "what": {query},
		"results_per_page": {"50"}, "max_days_old": {"7"}, "content-type": {"application/json"},
	}
	if location != "" && !strings.EqualFold(location, "remote") {
		v.Set("where", location)
	}
	if strings.EqualFold(location, "remote") {
		v.Set("what", query+" remote")
	}
	var res struct {
		Results []struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
			RedirectURL string `json:"redirect_url"`
			Created     string `json:"created"`
			Company     struct {
				DisplayName string `json:"display_name"`
			} `json:"company"`
			Location struct {
				DisplayName string `json:"display_name"`
			} `json:"location"`
		} `json:"results"`
	}
	if err := getJSON(ctx, fmt.Sprintf("https://api.adzuna.com/v1/api/jobs/%s/search/1?%s", s.Country, v.Encode()), nil, &res); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(res.Results))
	for _, r := range res.Results {
		desc := utils.StripHTML(r.Description)
		out = append(out, Posting{
			Source: "Adzuna", ExternalID: r.ID, Title: utils.StripHTML(r.Title), Company: r.Company.DisplayName,
			Location: r.Location.DisplayName, Description: desc, URL: r.RedirectURL, ApplyEmail: utils.ExtractEmail(desc), PostedAt: r.Created,
		})
	}
	return out, nil
}

// ---------------- Himalayas (free, no key) ----------------

type Himalayas struct{ Country string }

func (Himalayas) Name() string { return "Himalayas" }
func (Himalayas) Remote() bool { return true }

func (s Himalayas) Search(ctx context.Context, query, _ string) ([]Posting, error) {
	var out []Posting
	for page := 1; page <= 3; page++ {
		v := url.Values{"q": {Keyword(query)}, "page": {fmt.Sprint(page)}}
		if s.Country != "" {
			v.Set("country", s.Country)
		}
		var res struct {
			Jobs []struct {
				Title                string   `json:"title"`
				CompanyName          string   `json:"companyName"`
				LocationRestrictions []string `json:"locationRestrictions"`
				Seniority            []string `json:"seniority"`
				Description          string   `json:"description"`
				PubDate              int64    `json:"pubDate"`
				ApplicationLink      string   `json:"applicationLink"`
				GUID                 string   `json:"guid"`
			} `json:"jobs"`
		}
		if err := getJSON(ctx, "https://himalayas.app/jobs/api/search?"+v.Encode(), nil, &res); err != nil {
			if page == 1 {
				return nil, err
			}
			break
		}
		for _, j := range res.Jobs {
			loc := "Remote"
			switch n := len(j.LocationRestrictions); {
			case n > 4 && s.Country != "":
				loc = fmt.Sprintf("Remote – %s + %d more countries", s.Country, n-1)
			case n > 4:
				loc = fmt.Sprintf("Remote – %d countries", n)
			case n > 0:
				loc = "Remote – " + strings.Join(j.LocationRestrictions, ", ")
			}
			desc := utils.StripHTML(j.Description)
			if len(j.Seniority) > 0 {
				desc = "Seniority: " + strings.Join(j.Seniority, ", ") + "\n\n" + desc
			}
			posted := ""
			if j.PubDate > 0 {
				posted = time.Unix(j.PubDate, 0).UTC().Format(time.RFC3339)
			}
			out = append(out, Posting{
				Source: "Himalayas", ExternalID: j.GUID, Title: j.Title, Company: j.CompanyName, Location: loc,
				Description: desc, URL: j.ApplicationLink, ApplyEmail: utils.ExtractEmail(desc), PostedAt: posted,
			})
		}
		if len(res.Jobs) < 20 {
			break
		}
	}
	return out, nil
}

// ---------------- Remotive (free, no key) ----------------

type Remotive struct{ Country string }

func (Remotive) Name() string { return "Remotive" }
func (Remotive) Remote() bool { return true }

func (s Remotive) Search(ctx context.Context, query, _ string) ([]Posting, error) {
	u := "https://remotive.com/api/remote-jobs?" + url.Values{"search": {Keyword(query)}, "limit": {"50"}}.Encode()
	var res struct {
		Jobs []struct {
			ID          int    `json:"id"`
			URL         string `json:"url"`
			Title       string `json:"title"`
			CompanyName string `json:"company_name"`
			Location    string `json:"candidate_required_location"`
			Description string `json:"description"`
			PubDate     string `json:"publication_date"`
		} `json:"jobs"`
	}
	if err := getJSON(ctx, u, nil, &res); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(res.Jobs))
	for _, j := range res.Jobs {
		if !openTo(j.Location, s.Country) {
			continue // e.g. "USA only" – you can't apply from your country
		}
		desc := utils.StripHTML(j.Description)
		out = append(out, Posting{
			Source: "Remotive", ExternalID: fmt.Sprint(j.ID), Title: j.Title, Company: j.CompanyName,
			Location: "Remote – " + j.Location, Description: desc, URL: j.URL, ApplyEmail: utils.ExtractEmail(desc), PostedAt: j.PubDate,
		})
	}
	return out, nil
}

// ---------------- Jobicy (free, no key) ----------------

type Jobicy struct{ Country string }

func (Jobicy) Name() string { return "Jobicy" }
func (Jobicy) Remote() bool { return true }

func (s Jobicy) Search(ctx context.Context, query, _ string) ([]Posting, error) {
	u := "https://jobicy.com/api/jobs?" + url.Values{"count": {"50"}, "tag": {Keyword(query)}}.Encode()
	var res struct {
		Jobs []struct {
			ID          json.Number `json:"id"`
			URL         string      `json:"url"`
			JobTitle    string      `json:"jobTitle"`
			CompanyName string      `json:"companyName"`
			JobGeo      string      `json:"jobGeo"`
			JobLevel    string      `json:"jobLevel"`
			Description string      `json:"jobDescription"`
			PubDate     string      `json:"pubDate"`
		} `json:"jobs"`
	}
	if err := getJSON(ctx, u, nil, &res); err != nil {
		return nil, err
	}
	out := make([]Posting, 0, len(res.Jobs))
	for _, j := range res.Jobs {
		if !openTo(j.JobGeo, s.Country) {
			continue
		}
		desc := utils.StripHTML(j.Description)
		if j.JobLevel != "" {
			desc = "Level: " + j.JobLevel + "\n\n" + desc
		}
		out = append(out, Posting{
			Source: "Jobicy", ExternalID: j.ID.String(), Title: utils.StripHTML(j.JobTitle), Company: j.CompanyName,
			Location: "Remote – " + j.JobGeo, Description: desc, URL: j.URL, ApplyEmail: utils.ExtractEmail(desc), PostedAt: j.PubDate,
		})
	}
	return out, nil
}
