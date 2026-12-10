// Package contacts finds a company's official website, HR / careers emails and LinkedIn company page,
// so you can send your résumé straight to the company instead of only applying through a job board.
//
// Everything is free and polite: it only reads the job post you opened and a handful of public pages on
// the company's own website (home, careers, contact, about). It never scrapes LinkedIn or search engines;
// for those it gives you ready-made search links that open in your browser.
package contacts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"hireboat/models"
)

// Email is one address you could send your résumé to.
type Email = models.ContactEmail

type Input struct {
	Company     string
	Website     string // already known (from the job source or typed by you); empty = discover it
	LinkedIn    string
	JobURL      string
	Description string
	ApplyEmail  string
}

type Result struct {
	Website  string   `json:"website"`
	LinkedIn string   `json:"linkedin"`
	Emails   []Email  `json:"emails"`
	Notes    []string `json:"notes"`
}

// ---------------------------------------------------------------- regexes & lists

var (
	emailRe       = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9\-]+(\.[A-Za-z0-9\-]+)*\.[A-Za-z]{2,24}`)
	obfuscatedRe  = regexp.MustCompile(`(?i)\b([a-z0-9._%+\-]+)\s*[\[(]\s*at\s*[\])]\s*([a-z0-9\-]+(?:\s*[\[(]\s*dot\s*[\])]\s*[a-z0-9\-]+)+)\b`)
	dotRe         = regexp.MustCompile(`(?i)\s*[\[(]\s*dot\s*[\])]\s*`)
	urlRe         = regexp.MustCompile(`(?i)\b((?:https?://|www\.)[^\s<>"'()\[\]{}]+)`)
	hrefRe        = regexp.MustCompile(`(?i)href\s*=\s*["']([^"'#]+)["']`)
	linkedinCoRe  = regexp.MustCompile(`(?i)(?:https?://)?(?:[a-z]{2,3}\.)?linkedin\.com/(?:company|school|showcase)/([A-Za-z0-9\-_.%]+)`)
	titleRe       = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	tagRe         = regexp.MustCompile(`(?s)<[^>]*>`)
	scriptStyleRe = regexp.MustCompile(`(?is)<(script|style|noscript)[^>]*>.*?</(script|style|noscript)>`)
	mailtoRe      = regexp.MustCompile(`(?i)mailto:([^"'?>\s\\&]+)`)
	validEmailRe  = regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9\-]+(\.[a-z0-9\-]+)*\.[a-z]{2,24}$`)
	wordRe        = regexp.MustCompile(`[a-z][a-z0-9+#]{4,}`)
	hashLocalRe   = regexp.MustCompile(`^[0-9a-f]{16,}$`)
	assetRe       = regexp.MustCompile(`\.(pdf|jpg|jpeg|png|gif|svg|zip|css|js|xml|webp|mp4)$`)
)

// Job boards, ATS (applicant tracking systems) and big platforms: never the company's own website.
var notCompanySites = []string{
	"linkedin.com", "naukri.com", "indeed.com", "glassdoor.", "monster.", "foundit.in", "shine.com", "timesjobs.com",
	"instahyre.com", "hirist.", "iimjobs.com", "cutshort.io", "wellfound.com", "angel.co", "internshala.com", "apna.co",
	"adzuna.", "remotive.com", "himalayas.app", "jobicy.com", "weworkremotely.com", "remoteok.", "remote.co", "ziprecruiter.",
	"simplyhired.", "careerbuilder.", "dice.com", "google.com", "goo.gl", "bit.ly", "tinyurl.com", "lnkd.in", "t.co",
	"greenhouse.io", "lever.co", "myworkdayjobs.com", "workday.com", "smartrecruiters.com", "ashbyhq.com", "bamboohr.com",
	"workable.com", "recruitee.com", "breezy.hr", "jazzhr.com", "applytojob.com", "icims.com", "taleo.net", "successfactors.",
	"zohorecruit.", "zoho.com", "freshteam.com", "keka.com", "darwinbox.", "teamtailor.com", "personio.", "jobvite.com",
	"rippling.com", "dover.com", "pinpointhq.com", "homerun.co", "jobs.ashbyhq", "oraclecloud.com", "turbohire.co",
	"superset.com", "jsearch", "rapidapi.com", "facebook.com", "instagram.com", "twitter.com", "x.com",
	"youtube.com", "github.com", "medium.com", "wikipedia.org", "apple.com", "play.google", "forms.gle", "typeform.com",
	"calendly.com", "notion.site", "notion.so", "docs.google", "drive.google", "w3.org", "schema.org", "gstatic.com",
	"googleapis.com", "cloudflare.com", "jquery.com", "wordpress.org", "gravatar.com", "sentry.io", "wixpress.com",
}

// Free mailbox providers: a company HR person may use one, but its domain is never the company website.
var freeMail = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "yahoo.com": true, "yahoo.co.in": true, "outlook.com": true, "hotmail.com": true,
	"live.com": true, "rediffmail.com": true, "icloud.com": true, "protonmail.com": true, "proton.me": true, "aol.com": true, "zoho.com": true,
}

// Addresses that are never useful for a job application.
var junkLocal = []string{"noreply", "no-reply", "donotreply", "do-not-reply", "mailer-daemon", "postmaster", "abuse", "privacy",
	"gdpr", "dpo", "legal", "unsubscribe", "webmaster", "example", "yourname", "your.name", "name", "email", "user", "test",
	"billing", "invoice", "accounts", "payments", "press", "media", "investor", "ir", "security", "spam",
	"sales", "partner", "marketing", "advertis", "sponsor", "procurement", "vendor", "compliance", "whistle", "ethics"}

var junkDomain = []string{"example.com", "example.org", "domain.com", "email.com", "yourcompany.com", "company.com", "sentry.io",
	"wixpress.com", "sentry-next.wixpress.com", "godaddy.com", "w3.org", "schema.org", "png", "jpg", "jpeg", "gif", "svg", "webp"}

var hrWords = []string{"hr", "career", "job", "recruit", "talent", "hiring", "hire", "people", "resume", "cv", "join", "work", "apply", "placement", "staffing", "humanresource", "team"}
var generalWords = []string{"info", "contact", "contato", "contacto", "kontakt", "hello", "hi", "enquir", "inquir", "office", "admin", "support", "connect", "reach", "team", "mail"}

// Pages on the company site most likely to list HR emails / LinkedIn.
var pageWords = []string{"career", "job", "join", "hiring", "work-with", "workwithus", "contact", "about", "team", "company", "reach", "hr"}
var commonPaths = []string{"/careers", "/contact", "/contact-us", "/about", "/jobs", "/about-us"}

// ---------------------------------------------------------------- HTTP (blocks local/private addresses)

var client = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout: 6 * time.Second,
			Control: func(_, address string, _ syscall.RawConn) error {
				host, _, err := net.SplitHostPort(address)
				if err != nil {
					return err
				}
				ip := net.ParseIP(host)
				if ip == nil || ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
					return errors.New("refusing to connect to a local/private address")
				}
				return nil
			},
		}).DialContext,
		TLSHandshakeTimeout:   6 * time.Second,
		ResponseHeaderTimeout: 8 * time.Second,
		MaxIdleConnsPerHost:   4,
	},
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return nil
	},
}

type page struct {
	URL   *url.URL // final URL after redirects
	HTML  string
	Title string
}

func fetch(ctx context.Context, raw string) (*page, error) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("bad url %q", raw)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36 HireBoat/1.0")
	req.Header.Set("Accept", "text/html,application/xhtml+xml;q=0.9,*/*;q=0.5")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "" && !strings.Contains(ct, "html") && !strings.Contains(ct, "text") {
		return nil, fmt.Errorf("not a web page (%s)", ct)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	h := string(b)
	p := &page{URL: resp.Request.URL, HTML: h}
	if m := titleRe.FindStringSubmatch(h); m != nil {
		p.Title = strings.TrimSpace(tagRe.ReplaceAllString(m[1], ""))
	}
	return p, nil
}

// ---------------------------------------------------------------- domain helpers

// Host returns the lower-case host without "www.".
func Host(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// rootDomain turns "careers.acme.co.in" into "acme.co.in" (good enough for websites, no public-suffix list needed).
func rootDomain(host string) string {
	parts := strings.Split(host, ".")
	if len(parts) <= 2 {
		return host
	}
	n := 2
	sld := parts[len(parts)-2]
	if len(parts[len(parts)-1]) == 2 && (sld == "co" || sld == "com" || sld == "org" || sld == "net" || sld == "ac" || sld == "gov" || sld == "edu" || sld == "firm" || sld == "gen" || sld == "ind") {
		n = 3
	}
	return strings.Join(parts[len(parts)-n:], ".")
}

func isNotCompany(host string) bool {
	for _, b := range notCompanySites {
		if strings.HasSuffix(b, ".") {
			if strings.Contains(host, b) {
				return true
			}
		} else if host == b || strings.HasSuffix(host, "."+b) {
			return true
		}
	}
	return false
}

var companyNoise = map[string]bool{
	"pvt": true, "private": true, "ltd": true, "limited": true, "llc": true, "llp": true, "inc": true, "corp": true, "corporation": true,
	"co": true, "company": true, "gmbh": true, "ag": true, "sa": true, "bv": true, "plc": true, "the": true, "and": true, "of": true,
	"group": true, "india": true, "global": true, "international": true, "intl": true, "holdings": true, "&": true,
}

// nameTokens: "PradeepIT Consulting Services Pvt Ltd" → ["pradeepit", "consulting", "services"].
func nameTokens(company string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(strings.ToLower(company), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if !companyNoise[w] && len(w) >= 2 {
			out = append(out, w)
		}
	}
	return out
}

// domainMatchesCompany: does "acmetech.io" look like it belongs to "Acme Technologies"?
func domainMatchesCompany(host, company string) bool {
	toks := nameTokens(company)
	if len(toks) == 0 {
		return false
	}
	label := strings.ReplaceAll(strings.Split(rootDomain(host), ".")[0], "-", "")
	first := toks[0]
	if len(first) >= 3 && strings.Contains(label, first) {
		return true
	}
	// "pradeepitconsulting.com" for "PradeepIT Consulting Services" (label is a prefix of the full name)
	if joined := strings.Join(toks, ""); len(label) >= 4 && strings.HasPrefix(joined, label) {
		return true
	}
	// acronym: "Tata Consultancy Services" → "tcs"
	if len(toks) >= 2 {
		ac := ""
		for _, t := range toks {
			ac += t[:1]
		}
		if label == ac {
			return true
		}
	}
	return false
}

// pageMentionsCompany checks a home page really belongs to the company (used for guessed domains).
func pageMentionsCompany(p *page, company string) bool {
	toks := nameTokens(company)
	if len(toks) == 0 {
		return false
	}
	text := strings.ToLower(p.Title + " " + p.HTML[:min(len(p.HTML), 300_000)])
	return strings.Contains(text, toks[0]) || strings.Contains(strings.ReplaceAll(text, " ", ""), strings.Join(toks, ""))
}

// ---------------------------------------------------------------- extraction

func cleanLinkedIn(m []string) string {
	slug := strings.TrimRight(m[1], "./")
	if slug == "" || strings.EqualFold(slug, "linkedin") {
		return ""
	}
	kind := "company"
	if l := strings.ToLower(m[0]); strings.Contains(l, "/school/") {
		kind = "school"
	} else if strings.Contains(l, "/showcase/") {
		kind = "showcase"
	}
	return "https://www.linkedin.com/" + kind + "/" + slug + "/"
}

// linkedInFor returns the best LinkedIn company link in text (prefers one whose slug matches the company).
func linkedInFor(text, company string) string {
	var first string
	toks := nameTokens(company)
	for _, m := range linkedinCoRe.FindAllStringSubmatch(text, -1) {
		l := cleanLinkedIn(m)
		if l == "" {
			continue
		}
		if first == "" {
			first = l
		}
		slug := strings.ToLower(strings.ReplaceAll(m[1], "-", ""))
		if len(toks) > 0 && strings.Contains(slug, toks[0]) {
			return l
		}
	}
	return first
}

func emailsIn(text string) []string {
	var out []string
	for _, m := range emailRe.FindAllString(text, -1) {
		out = append(out, m)
	}
	for _, m := range obfuscatedRe.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1]+"@"+dotRe.ReplaceAllString(m[2], "."))
	}
	return out
}

func cleanEmail(addr string) string {
	return strings.ToLower(strings.Trim(addr, `.-_ \/"'`)) // also strips "\" left over from JSON-escaped HTML
}

func classify(addr string) (kind string, ok bool) {
	addr = cleanEmail(addr)
	if !validEmailRe.MatchString(addr) {
		return "", false
	}
	at := strings.LastIndex(addr, "@")
	local, domain := addr[:at], addr[at+1:]
	for _, d := range junkDomain {
		if domain == d || strings.HasSuffix(domain, "."+d) || strings.HasSuffix(domain, d) && !strings.Contains(d, ".") {
			return "", false
		}
	}
	if len(local) > 40 || hashLocalRe.MatchString(local) {
		return "", false // tracking ids, hashes
	}
	for _, j := range junkLocal {
		if local == j || strings.HasPrefix(local, j+".") || strings.HasPrefix(local, j+"-") || strings.HasPrefix(local, j+"_") ||
			(len(j) > 4 && strings.Contains(local, j)) {
			return "", false
		}
	}
	for _, w := range hrWords {
		if local == w || strings.Contains(local, w) && len(w) >= 3 || strings.HasPrefix(local, w+".") || strings.HasPrefix(local, w+"-") {
			return "hr", true
		}
	}
	for _, w := range generalWords {
		if strings.Contains(local, w) {
			return "general", true
		}
	}
	return "person", true
}

type collector struct {
	mu     sync.Mutex
	emails map[string]*Email
	order  []string
}

func (c *collector) add(addr, source string, allowDomain func(string) bool) {
	addr = cleanEmail(addr)
	kind, ok := classify(addr)
	if !ok {
		return
	}
	domain := addr[strings.LastIndex(addr, "@")+1:]
	if allowDomain != nil && !allowDomain(domain) {
		return
	}
	c.put(Email{Address: addr, Kind: kind, Source: source})
}

func (c *collector) put(e Email) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.emails == nil {
		c.emails = map[string]*Email{}
	}
	if _, seen := c.emails[e.Address]; seen {
		return
	}
	c.emails[e.Address] = &e
	c.order = append(c.order, e.Address)
}

func (c *collector) list() []Email {
	rank := map[string]int{"hr": 0, "person": 1, "general": 2, "guess": 3}
	out := make([]Email, 0, len(c.order))
	for _, a := range c.order {
		out = append(out, *c.emails[a])
	}
	sort.SliceStable(out, func(i, j int) bool {
		// emails found in the job post first: they were written for this exact vacancy
		pi, pj := out[i].Source == "job post", out[j].Source == "job post"
		if pi != pj {
			return pi
		}
		return rank[out[i].Kind] < rank[out[j].Kind]
	})
	return out
}

func (c *collector) hasKind(kinds ...string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, e := range c.emails {
		for _, k := range kinds {
			if e.Kind == k {
				return true
			}
		}
	}
	return false
}

// interestingLinks returns absolute same-site links on p that look like careers/contact/about pages.
func interestingLinks(p *page, site string) []string {
	seen := map[string]bool{}
	var out []string
	for _, m := range hrefRe.FindAllStringSubmatch(p.HTML, -1) {
		ref, err := url.Parse(strings.TrimSpace(m[1]))
		if err != nil {
			continue
		}
		abs := p.URL.ResolveReference(ref)
		if abs.Scheme != "http" && abs.Scheme != "https" {
			continue
		}
		h := strings.TrimPrefix(strings.ToLower(abs.Hostname()), "www.")
		if rootDomain(h) != rootDomain(site) {
			continue
		}
		path := strings.ToLower(abs.Path)
		if path == "" || path == "/" || assetRe.MatchString(path) {
			continue
		}
		hit := false
		for _, w := range pageWords {
			if strings.Contains(path, w) || strings.HasPrefix(h, w) { // careers.acme.com
				hit = true
				break
			}
		}
		abs.Fragment, abs.RawQuery = "", ""
		key := abs.String()
		if hit && !seen[key] {
			seen[key] = true
			out = append(out, key)
		}
	}
	// careers/jobs pages first, then contact, then the rest
	score := func(u string) int {
		l := strings.ToLower(u)
		switch {
		case strings.Contains(l, "career") || strings.Contains(l, "job") || strings.Contains(l, "join") || strings.Contains(l, "hiring"):
			return 0
		case strings.Contains(l, "contact"):
			return 1
		}
		return 2
	}
	sort.SliceStable(out, func(i, j int) bool { return score(out[i]) < score(out[j]) })
	return out
}

func shortURL(u *url.URL) string {
	return strings.TrimPrefix(u.Hostname(), "www.") + strings.TrimRight(u.Path, "/")
}

// ---------------------------------------------------------------- website discovery

// candidateSites lists possible company websites from what we already have, best first.
func candidateSites(in Input) []string {
	var out []string
	seen := map[string]bool{}
	add := func(h string) {
		if h == "" || isNotCompany(h) || freeMail[h] || seen[rootDomain(h)] {
			return
		}
		seen[rootDomain(h)] = true
		out = append(out, rootDomain(h))
	}
	// 1. Domain of an email in the post (hr@acme.com → acme.com).
	for _, e := range append([]string{in.ApplyEmail}, emailsIn(in.Description)...) {
		if i := strings.LastIndex(e, "@"); i > 0 {
			if d := strings.ToLower(e[i+1:]); domainMatchesCompany(d, in.Company) {
				add(d)
			}
		}
	}
	// 2. Apply link on the company's own site (careers.acme.com/jobs/123).
	if h := Host(in.JobURL); h != "" && domainMatchesCompany(h, in.Company) {
		add(h)
	}
	// 3. Links in the description that look like the company.
	for _, u := range urlRe.FindAllString(in.Description, -1) {
		if h := Host(strings.TrimRight(u, ".,;:!")); domainMatchesCompany(h, in.Company) {
			add(h)
		}
	}
	// 4. Any company-looking email domain / apply host even if the name doesn't match (e.g. brand ≠ legal name).
	for _, e := range append([]string{in.ApplyEmail}, emailsIn(in.Description)...) {
		if i := strings.LastIndex(e, "@"); i > 0 {
			add(strings.ToLower(e[i+1:]))
		}
	}
	if h := Host(in.JobURL); h != "" {
		add(h)
	}
	return out
}

// guessSites builds likely domains from the company name: "Acme Technologies Pvt Ltd" → acme.com, acmetechnologies.com, acme.in…
func guessSites(company string) []string {
	toks := nameTokens(company)
	if len(toks) == 0 {
		return nil
	}
	bases := []string{toks[0]}
	if len(toks) > 1 {
		bases = append([]string{strings.Join(toks, "")}, bases...)
		if len(toks) > 2 {
			bases = append(bases, toks[0]+toks[1])
		}
	}
	var out []string
	seen := map[string]bool{}
	for _, b := range bases {
		if len(b) < 3 {
			continue
		}
		for _, tld := range []string{".com", ".in", ".io", ".ai", ".co", ".co.in", ".tech"} {
			if !seen[b+tld] {
				seen[b+tld] = true
				out = append(out, b+tld)
			}
		}
	}
	if len(out) > 14 {
		out = out[:14]
	}
	return out
}

// findJobPageSite looks at the job's own page (ATS pages like Lever/Greenhouse link to the company home page).
func findJobPageSite(ctx context.Context, in Input) (site, linkedin string) {
	h := Host(in.JobURL)
	if h == "" || strings.Contains(h, "linkedin.com") || strings.Contains(h, "indeed.") || strings.Contains(h, "naukri.com") || strings.Contains(h, "glassdoor.") {
		return "", ""
	}
	p, err := fetch(ctx, in.JobURL)
	if err != nil {
		return "", ""
	}
	linkedin = linkedInFor(p.HTML, in.Company)
	for _, m := range hrefRe.FindAllStringSubmatch(p.HTML, -1) {
		if hh := Host(m[1]); strings.HasPrefix(m[1], "http") && hh != "" && !isNotCompany(hh) && domainMatchesCompany(hh, in.Company) {
			return rootDomain(hh), linkedin
		}
	}
	return "", linkedin
}

var stopWords = map[string]bool{"about": true, "their": true, "there": true, "which": true, "would": true, "should": true, "these": true,
	"other": true, "years": true, "experience": true, "working": true, "skills": true, "ability": true, "strong": true, "team": true,
	"teams": true, "where": true, "while": true, "with": true, "within": true, "using": true, "build": true, "building": true, "looking": true,
	"knowledge": true, "understanding": true, "excellent": true, "required": true, "preferred": true, "including": true, "across": true}

// descWords returns the distinctive words of a job description (used to check a guessed website is the right company).
func descWords(desc string) map[string]bool {
	out := map[string]bool{}
	for _, w := range wordRe.FindAllString(strings.ToLower(desc), -1) {
		if !stopWords[w] {
			out[w] = true
		}
	}
	return out
}

// overlap counts how many of the description's words appear in the page text.
func overlap(p *page, words map[string]bool) int {
	text := strings.ToLower(tagRe.ReplaceAllString(scriptStyleRe.ReplaceAllString(p.HTML, " "), " "))
	seen := map[string]bool{}
	for _, w := range wordRe.FindAllString(text, -1) {
		if words[w] {
			seen[w] = true
		}
	}
	return len(seen)
}

// probeGuesses tries the guessed domains at the same time and returns the one whose home page mentions the
// company and has the most in common with the job description (ties: earlier = more likely domain).
func probeGuesses(ctx context.Context, company, desc string, guesses []string) (string, *page) {
	type hit struct {
		p     *page
		ok    bool
		score int
	}
	words := descWords(desc)
	res := make([]hit, len(guesses))
	var wg sync.WaitGroup
	for i, g := range guesses {
		wg.Add(1)
		go func(i int, g string) {
			defer wg.Done()
			if _, err := net.DefaultResolver.LookupHost(ctx, g); err != nil {
				return
			}
			p, err := fetch(ctx, "https://"+g)
			if err != nil {
				p, err = fetch(ctx, "http://"+g)
			}
			if err == nil && pageMentionsCompany(p, company) && !isNotCompany(Host(p.URL.String())) {
				res[i] = hit{p, true, overlap(p, words)}
			}
		}(i, g)
	}
	wg.Wait()
	best := -1
	for i, r := range res {
		if r.ok && (best < 0 || r.score > res[best].score) {
			best = i
		}
	}
	if best < 0 {
		return "", nil
	}
	return Host(res[best].p.URL.String()), res[best].p
}

// hasMX reports whether the domain can receive email.
func hasMX(ctx context.Context, domain string) bool {
	mx, err := net.DefaultResolver.LookupMX(ctx, domain)
	return err == nil && len(mx) > 0
}

// ---------------------------------------------------------------- main entry

// FromPost returns the emails written in the job post itself (no network access).
func FromPost(applyEmail, description string) []Email {
	col := &collector{}
	if applyEmail != "" {
		col.add(applyEmail, "job post", nil)
	}
	for _, e := range emailsIn(description) {
		col.add(e, "job post", nil)
	}
	return col.list()
}

// Find looks for the company's website, HR emails and LinkedIn page. It takes at most ~25 seconds.
func Find(ctx context.Context, in Input) *Result {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	res := &Result{LinkedIn: in.LinkedIn, Notes: []string{}}
	col := &collector{}

	// 1. The job post itself.
	for _, e := range FromPost(in.ApplyEmail, in.Description) {
		col.put(e)
	}
	if res.LinkedIn == "" {
		res.LinkedIn = linkedInFor(in.Description, in.Company)
	}

	// 2. The company website.
	site := Host(in.Website)
	var home *page
	if site == "" {
		if c := candidateSites(in); len(c) > 0 {
			site = c[0]
		}
	}
	if site == "" {
		s, li := findJobPageSite(ctx, in)
		site = s
		if res.LinkedIn == "" {
			res.LinkedIn = li
		}
	}
	if site == "" {
		var p *page
		site, p = probeGuesses(ctx, in.Company, in.Description, guessSites(in.Company))
		home = p
		if site != "" {
			res.Notes = append(res.Notes, "Website guessed from the company name – check it's the right company.")
		}
	}
	if site == "" {
		res.Notes = append(res.Notes, "Couldn't find the company website automatically. Paste it below and search again.")
	} else {
		res.Website = "https://" + site
		siteRoot := rootDomain(site)
		allow := func(domain string) bool {
			return rootDomain(domain) == siteRoot || freeMail[domain] || domainMatchesCompany(domain, in.Company)
		}
		if home == nil {
			var err error
			if home, err = fetch(ctx, res.Website); err != nil {
				home, err = fetch(ctx, "http://"+site)
			}
			if err != nil {
				res.Notes = append(res.Notes, "The company website didn't open from here ("+err.Error()+"). Try opening it in your browser.")
			}
		}
		if home != nil {
			if h := Host(home.URL.String()); h != "" && !isNotCompany(h) {
				res.Website = home.URL.Scheme + "://" + home.URL.Hostname() // follow redirects (acme.com → www.acme.co.in)
				siteRoot = rootDomain(h)
			}
			scan := func(p *page) {
				src := shortURL(p.URL)
				for _, m := range mailtoRe.FindAllStringSubmatch(p.HTML, -1) {
					addr, _ := url.QueryUnescape(m[1])
					col.add(addr, src, allow)
				}
				text := tagRe.ReplaceAllString(scriptStyleRe.ReplaceAllString(p.HTML, " "), " ")
				for _, e := range emailsIn(text) {
					col.add(e, src, allow)
				}
				if res.LinkedIn == "" {
					res.LinkedIn = linkedInFor(p.HTML, in.Company)
				}
			}
			scan(home)

			// Careers / contact / about pages: linked from the home page, plus the usual paths.
			pages := interestingLinks(home, Host(home.URL.String()))
			base := strings.TrimRight(res.Website, "/")
			for _, p := range commonPaths {
				pages = append(pages, base+p)
			}
			seen := map[string]bool{strings.TrimRight(home.URL.String(), "/"): true}
			var todo []string
			for _, p := range pages {
				k := strings.TrimRight(p, "/")
				if !seen[k] {
					seen[k] = true
					todo = append(todo, p)
				}
			}
			if len(todo) > 8 {
				todo = todo[:8]
			}
			var wg sync.WaitGroup
			var mu sync.Mutex
			results := make([]*page, len(todo))
			for i, u := range todo {
				wg.Add(1)
				go func(i int, u string) {
					defer wg.Done()
					if p, err := fetch(ctx, u); err == nil && rootDomain(Host(p.URL.String())) == siteRoot {
						mu.Lock()
						results[i] = p
						mu.Unlock()
					}
				}(i, u)
			}
			wg.Wait()
			for _, p := range results {
				if p != nil {
					scan(p)
				}
			}
		}

		// 3. No HR email published? Suggest the usual HR addresses for the domain (only if it accepts email).
		if !col.hasKind("hr") && hasMX(ctx, siteRoot) {
			for _, local := range []string{"hr", "careers", "jobs"} {
				col.put(Email{Address: local + "@" + siteRoot, Kind: "guess", Source: "common HR address (not verified)"})
			}
		}
	}

	res.Emails = []Email{}
	general := 0
	for _, e := range col.list() {
		if e.Kind == "general" {
			if general++; general > 4 { // big companies list a dozen regional info@ inboxes
				continue
			}
		}
		res.Emails = append(res.Emails, e)
	}
	if len(res.Emails) > 12 {
		res.Emails = res.Emails[:12]
	}
	if res.LinkedIn == "" {
		res.Notes = append(res.Notes, "LinkedIn page not found on the website – use \"Search on LinkedIn\".")
	}
	return res
}
