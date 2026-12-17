package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"hireboat/config"
	"hireboat/jobsources"
	"hireboat/models"
	mrepo "hireboat/repo/masters"
	"hireboat/resume"
	"hireboat/utils"
)

type SearchServiceInterface interface {
	RunSearch(ctx context.Context, userId int64, trigger string, opt *models.SearchOptions) (*models.SearchResult, error)
	SourceNames() []string
	BackfillCountry()
}

type SearchService struct {
}

// only one search at a time per user (manual or automatic)
var searchLocks sync.Map // userId → *sync.Mutex

// sources are the job sites to search (all free; JSearch and Adzuna need a free key in .env).
func (s *SearchService) sources() []jobsources.Source {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil
	}
	var src []jobsources.Source
	if cfg.JSearchKey != "" {
		src = append(src, jobsources.JSearch{Key: cfg.JSearchKey, Country: cfg.AdzunaCountry})
	}
	if cfg.AdzunaAppID != "" && cfg.AdzunaAppKey != "" {
		src = append(src, jobsources.Adzuna{AppID: cfg.AdzunaAppID, AppKey: cfg.AdzunaAppKey, Country: cfg.AdzunaCountry})
	}
	if cfg.EnableHimalayas {
		src = append(src, jobsources.Himalayas{Country: cfg.Country})
	}
	if cfg.EnableRemotive {
		src = append(src, jobsources.Remotive{Country: cfg.Country})
	}
	if cfg.EnableJobicy {
		src = append(src, jobsources.Jobicy{Country: cfg.Country})
	}
	return src
}

func (s *SearchService) SourceNames() []string {
	names := []string{}
	for _, src := range s.sources() {
		names = append(names, src.Name())
	}
	return names
}

// RunSearch searches every job source for each role × place and keeps the jobs whose skills match your résumé.
// opt (may be nil) overrides the roles, places and experience from Settings.
func (s *SearchService) RunSearch(ctx context.Context, userId int64, trigger string, opt *models.SearchOptions) (*models.SearchResult, error) {
	lock, _ := searchLocks.LoadOrStore(userId, &sync.Mutex{})
	searchMu := lock.(*sync.Mutex)
	if !searchMu.TryLock() {
		return nil, errors.New("a search is already running – please wait")
	}
	defer searchMu.Unlock()

	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	cur, err := ResumeRepo.GetCurrentResume(userId)
	if err != nil {
		return nil, errors.New("upload your résumé first")
	}

	// What to search: the search box (opt) or your Settings.
	titles := utils.SplitCSV(st.JobTitles)
	locs := utils.SplitCSV(st.Locations)
	skills := cur.Skills
	explicitRoles := false
	if opt != nil {
		if roles := cleanList(opt.Roles); len(roles) > 0 {
			titles, explicitRoles = roles, true
			// You asked for these roles, so count their skills as yours when scoring
			// (otherwise e.g. a "PHP" search would drop every PHP job if PHP isn't in your résumé).
			skills = resume.MergeSkills(skills, resume.DetectSkills(strings.Join(roles, "\n")))
		}
		if l := cleanList(opt.Locations); len(l) > 0 {
			locs = l
		}
		if opt.ExperienceYears != nil && *opt.ExperienceYears >= 0 {
			st.ExperienceYears = *opt.ExperienceYears
		}
		if opt.Save {
			st.JobTitles, st.Locations = strings.Join(titles, ", "), strings.Join(locs, ", ")
			SettingsService := SettingsServiceInterface(&SettingsService{})
			if err := SettingsService.SaveSettings(userId, st); err != nil {
				return nil, err
			}
		}
	}
	if len(titles) == 0 {
		titles = resume.SuggestTitles(cur.Skills)
	}
	if len(titles) == 0 {
		return nil, errors.New("add at least one role to search for (e.g. Golang, DevOps, Java)")
	}
	if len(locs) == 0 {
		locs = []string{""}
	}
	srcs := s.sources()
	if len(srcs) == 0 {
		return nil, errors.New("no job sources configured (set ENABLE_REMOTIVE=true or add free JSearch / Adzuna keys)")
	}

	res := &models.SearchResult{Errors: []string{}, BySource: map[string]int{}}
	SearchRunRepo := mrepo.SearchRunRepositoryInterface(&mrepo.SearchRunRepository{})
	runId, _ := SearchRunRepo.AddNewSearchRun(userId, trigger)
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})

	seen := map[string]bool{}
	for _, src := range srcs {
		queried := map[string]bool{}
		for _, title := range titles {
			srcLocs := locs
			if src.Remote() {
				// Remote-only boards: one query per keyword ("Golang Developer" and "Go Developer" → "golang").
				kw := jobsources.Keyword(title)
				if queried[kw] {
					continue
				}
				queried[kw] = true
				srcLocs = []string{""}
			}
			for _, loc := range srcLocs {
				postings, err := src.Search(ctx, title, loc)
				if err != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("%s (%s %s): %v", src.Name(), title, loc, err))
					continue
				}
				for _, p := range postings {
					key := p.Source + "|" + p.ExternalID
					if seen[key] || p.ExternalID == "" {
						continue
					}
					seen[key] = true
					res.Found++

					inCountry := jobsources.InCountry(p.Location, cfg.Country)
					if st.OnlyCountry && !inCountry {
						res.Outside++
						continue
					}
					fit, minYears := resume.ExperienceFit(st.ExperienceYears, p.Title, p.Description)
					if st.HideSenior && !fit {
						res.TooSenior++
						continue
					}
					score, matched, missing := resume.Match(skills, p.Title, p.Description, titles)
					// A job whose title is exactly a role you typed in the search box is always kept.
					if score < cfg.MatchThreshold && !(explicitRoles && titleHasRole(p.Title, titles)) {
						continue
					}
					res.Matched++
					res.BySource[p.Source]++

					isNew, err := JobRepo.AddFoundJob(userId, p, score, matched, missing, minYears, inCountry)
					if err != nil {
						continue
					}
					if isNew {
						res.New++
					}
					JobRepo.MarkJobFoundBy(userId, runId, p.Source, p.ExternalID)
				}
			}
		}
	}
	SearchRunRepo.FinishSearchRun(runId, res)
	res.RunId = runId
	return res, nil
}

// BackfillCountry sets the "in your country" flag on jobs saved before this check existed.
func (s *SearchService) BackfillCountry() {
	cfg, err := config.LoadConfig()
	if err != nil {
		return
	}
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	jobs, err := JobRepo.FetchJobsWithoutCountry()
	if err != nil {
		return
	}
	for _, job := range jobs {
		JobRepo.UpdateJobInCountry(job.Id, job.Source == "Manual" || jobsources.InCountry(job.Location, cfg.Country))
	}
}

// cleanList trims, removes commas and duplicates: [" Golang ", "golang"] → ["Golang"].
func cleanList(in []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range in {
		v = strings.TrimSpace(strings.ReplaceAll(v, ",", " "))
		if v != "" && !seen[strings.ToLower(v)] {
			seen[strings.ToLower(v)] = true
			out = append(out, v)
		}
	}
	return out
}

var nonWordRe = regexp.MustCompile(`[^a-z0-9+#]+`)

// titleHasRole: does the job title contain one of the searched roles ("Golang" → "Senior Golang Engineer")?
// Whole words only, so "Go" doesn't match "MongoDB" or "Google".
func titleHasRole(title string, roles []string) bool {
	norm := func(x string) string {
		return " " + strings.TrimSpace(nonWordRe.ReplaceAllString(strings.ToLower(x), " ")) + " "
	}
	t := norm(title)
	for _, r := range roles {
		for _, k := range []string{norm(r), norm(jobsources.Keyword(r))} {
			if k == " golang " && strings.Contains(t, " go ") {
				return true
			}
			if strings.TrimSpace(k) != "" && strings.Contains(t, k) {
				return true
			}
		}
	}
	return false
}
