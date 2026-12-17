package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"hireboat/config"
	"hireboat/models"
	mrepo "hireboat/repo/masters"
	"hireboat/resume"
	"hireboat/utils"
)

type ResumeServiceInterface interface {
	UploadResume(userId int64, filename string, data []byte) (*models.Resume, error)
	UpdateResume(userId int64, req *models.ResumeUpdateRequest) (*models.Resume, error)
	SaveResumeVersion(userId int64, filename, filePath, content, note string, extraSkills []string) (*models.Resume, error)
}

type ResumeService struct {
}

// UploadResume reads a PDF/DOCX/TXT résumé, keeps the file and saves its text as a new version.
func (s *ResumeService) UploadResume(userId int64, filename string, data []byte) (*models.Resume, error) {
	text, err := resume.ExtractText(filename, data)
	if err != nil {
		return nil, err
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(cfg.DataDir, "uploads")
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(filename)))
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return nil, err
	}
	return s.SaveResumeVersion(userId, filename, path, text, "Uploaded "+filename, nil)
}

// UpdateResume creates a new version from edited text and/or newly learned skills.
func (s *ResumeService) UpdateResume(userId int64, req *models.ResumeUpdateRequest) (*models.Resume, error) {
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	cur, _ := ResumeRepo.GetCurrentResume(userId)
	content, filename := req.Content, "edited-resume.txt"
	if cur != nil {
		filename = cur.Filename
		if strings.TrimSpace(content) == "" {
			content = cur.Content
		}
	}

	// Make sure newly learned skills also appear in the résumé text.
	var missing []string
	for _, skill := range req.AddSkills {
		if skill = strings.TrimSpace(skill); skill != "" && !strings.Contains(strings.ToLower(content), strings.ToLower(skill)) {
			missing = append(missing, skill)
		}
	}
	if len(missing) > 0 {
		const section = "## Additional Skills\n- "
		if strings.Contains(content, section) {
			content = strings.Replace(content, section, section+strings.Join(missing, ", ")+", ", 1)
		} else {
			content = strings.TrimRight(content, "\n") + "\n\n" + section + strings.Join(missing, ", ") + "\n"
		}
	}

	note := req.Note
	if note == "" {
		note = "Edited in HireBoat"
		if len(req.AddSkills) > 0 {
			note = "Added skills: " + strings.Join(req.AddSkills, ", ")
		}
	}
	return s.SaveResumeVersion(userId, filename, "", content, note, req.AddSkills)
}

// SaveResumeVersion stores a new résumé version and makes it current.
// On the first upload it also pre-fills your profile (name, email, phone) and suggests job titles,
// and it re-scores every saved job against the new skills.
func (s *ResumeService) SaveResumeVersion(userId int64, filename, filePath, content, note string, extraSkills []string) (*models.Resume, error) {
	content = resume.Structure(strings.TrimSpace(content))
	if content == "" {
		return nil, errors.New("résumé text is empty")
	}
	skills := resume.MergeSkills(resume.DetectSkills(content), extraSkills)

	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	if err := ResumeRepo.AddNewResumeVersion(userId, filename, filePath, content, skills, note); err != nil {
		return nil, err
	}
	s.prefillProfile(userId, content, skills)
	s.rescoreJobs(userId, skills)
	return ResumeRepo.GetCurrentResume(userId)
}

func (s *ResumeService) prefillProfile(userId int64, content string, skills []string) {
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return
	}
	changed := false
	if st.FullName == "" {
		first := strings.SplitN(content, "\n", 2)[0]
		if name := strings.TrimSpace(strings.TrimPrefix(first, "# ")); len(name) > 1 && len(name) < 60 {
			st.FullName, changed = name, true
		}
	}
	if st.Email == "" {
		if e := utils.ExtractEmail(content); e != "" {
			st.Email, changed = e, true
		}
	}
	if st.Phone == "" {
		if p := utils.ExtractPhone(content); p != "" {
			st.Phone, changed = p, true
		}
	}
	if st.LinkedInURL == "" {
		if l := utils.ExtractLinkedIn(content); l != "" {
			st.LinkedInURL, changed = l, true
		}
	}
	if st.JobTitles == "" {
		st.JobTitles, changed = strings.Join(resume.SuggestTitles(skills), ", "), true
	}
	if changed {
		SettingsService := SettingsServiceInterface(&SettingsService{})
		SettingsService.SaveSettings(userId, st)
	}
}

func (s *ResumeService) rescoreJobs(userId int64, skills []string) {
	var titles []string
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	if st, err := SettingsRepo.GetSettings(userId); err == nil {
		titles = utils.SplitCSV(st.JobTitles)
	}
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	jobs, err := JobRepo.FetchJobsForRescore(userId)
	if err != nil {
		return
	}
	for _, job := range jobs {
		score, matched, missing := resume.Match(skills, job.Title, job.Description, titles)
		JobRepo.UpdateJobScore(userId, job.Id, score, matched, missing)
	}
}
