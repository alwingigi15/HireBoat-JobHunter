package service

import (
	"errors"
	"strings"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	"hireboat/resume"
	"hireboat/utils"
)

type JobServiceInterface interface {
	FetchJobs(userId int64, filter models.JobFilter) (*models.JobList, error)
	GetJobDetail(userId, id int64) (*models.JobDetail, error)
	AddNewJob(userId int64, req *models.JobRequest) (int64, error)
	UpdateJob(userId, id int64, req *models.JobUpdateRequest) error
}

type JobService struct {
}

var validJobStatus = map[string]bool{"new": true, "tailored": true, "applied": true, "ignored": true}

func (s *JobService) FetchJobs(userId int64, filter models.JobFilter) (*models.JobList, error) {
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	if st, err := SettingsRepo.GetSettings(userId); err == nil {
		filter.OnlyCountry = st.OnlyCountry // setting: only jobs in your country
	}
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	jobs, err := JobRepo.FetchJobs(userId, filter)
	if err != nil {
		return nil, err
	}
	sources, _ := JobRepo.FetchJobSources(userId)
	if sources == nil {
		sources = []string{}
	}
	return &models.JobList{Jobs: jobs, Sources: sources}, nil
}

// GetJobDetail returns the job, its job-specific résumé (made automatically the first time),
// the skills and key points of the job description, and the company contacts.
func (s *JobService) GetJobDetail(userId, id int64) (*models.JobDetail, error) {
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	job, err := JobRepo.GetJobByid(userId, id)
	if err != nil {
		return nil, errors.New("job not found")
	}

	text := job.Title + "\n" + job.Description
	skills := []models.JDSkill{}
	for _, skill := range resume.OrderedSkills(text) {
		skills = append(skills, models.JDSkill{Name: skill, Aliases: resume.SkillAliases(skill), Mentions: resume.CountSkill(skill, text)})
	}
	detail := &models.JobDetail{
		Job:       job,
		JDSkills:  skills,
		KeyPoints: resume.KeyPoints(job.Description, 10),
		Contacts:  JobRepo.GetJobContacts(userId, id),
	}

	TailorService := TailorServiceInterface(&TailorService{})
	if t, err := TailorService.TailoredForJob(userId, id); err == nil {
		detail.Tailored = t
	} else {
		detail.TailoredError = err.Error()
	}
	detail.PrepId, detail.ApplicationId = JobRepo.GetJobPrepAndApplication(userId, id)
	return detail, nil
}

// AddNewJob saves a job you found yourself and scores it against your résumé.
func (s *JobService) AddNewJob(userId int64, req *models.JobRequest) (int64, error) {
	if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Company) == "" {
		return 0, errors.New("title and company are required")
	}
	if req.Source == "" {
		req.Source = "Manual"
	}
	if req.ApplyEmail == "" {
		req.ApplyEmail = utils.ExtractEmail(req.Description)
	}
	req.ApplyEmail = strings.TrimSpace(req.ApplyEmail)

	var skills, titles []string
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	if cur, err := ResumeRepo.GetCurrentResume(userId); err == nil {
		skills = cur.Skills
	}
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	if st, err := SettingsRepo.GetSettings(userId); err == nil {
		titles = utils.SplitCSV(st.JobTitles)
	}
	score, matched, missing := resume.Match(skills, req.Title, req.Description, titles)

	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	return JobRepo.AddNewJob(userId, req, score, matched, missing, resume.RequiredYears(req.Description))
}

// UpdateJob changes the status, HR email, company website or LinkedIn page of a job.
func (s *JobService) UpdateJob(userId, id int64, req *models.JobUpdateRequest) error {
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	if req.Status != nil {
		if !validJobStatus[*req.Status] {
			return errors.New("invalid status")
		}
		if err := JobRepo.UpdateJobStatus(userId, id, *req.Status); err != nil {
			return err
		}
	}
	if req.ApplyEmail != nil {
		if err := JobRepo.UpdateJobApplyEmail(userId, id, strings.TrimSpace(*req.ApplyEmail)); err != nil {
			return err
		}
	}
	if req.CompanyWebsite != nil {
		website := NormalizeURL(*req.CompanyWebsite)
		req.CompanyWebsite = &website
	}
	if req.CompanyLinkedIn != nil {
		linkedin := NormalizeURL(*req.CompanyLinkedIn)
		req.CompanyLinkedIn = &linkedin
	}
	return JobRepo.UpdateJobCompany(userId, id, req.CompanyWebsite, req.CompanyLinkedIn)
}
