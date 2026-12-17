package service

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"hireboat/config"
	"hireboat/models"
	mrepo "hireboat/repo/masters"
	"hireboat/resume"
)

type TailorServiceInterface interface {
	TailorResume(userId, jobId int64) (*models.Tailored, error)
	TailoredForJob(userId, jobId int64) (*models.Tailored, error)
	UpdateTailored(userId, id int64, content string) (*models.Tailored, error)
}

// TailorService makes the job-specific résumé (text + PDF) from your master résumé.
type TailorService struct {
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9]+`)

func safeName(s string) string { return strings.Trim(unsafeName.ReplaceAllString(s, "_"), "_") }

// TailorResume (re)creates the job-specific résumé from the current master résumé.
func (s *TailorService) TailorResume(userId, jobId int64) (*models.Tailored, error) {
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	job, err := JobRepo.GetJobByid(userId, jobId)
	if err != nil {
		return nil, errors.New("job not found")
	}
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	cur, err := ResumeRepo.GetCurrentResume(userId)
	if err != nil {
		return nil, errors.New("upload your résumé first")
	}
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	out := resume.Tailor(resume.TailorInput{Resume: cur.Content, Title: job.Title, Company: job.Company, JD: job.Description, Years: st.ExperienceYears})

	dir := filepath.Join(cfg.DataDir, "tailored")
	os.MkdirAll(dir, 0o755)
	name := safeName(st.FullName)
	if name == "" {
		name = "My"
	}
	pdfPath := filepath.Join(dir, fmt.Sprintf("%s_Resume_%s_%d.pdf", name, safeName(job.Company), jobId))
	if err := resume.RenderPDF(out.Markdown, pdfPath); err != nil {
		return nil, fmt.Errorf("render PDF: %w", err)
	}

	TailoredRepo := mrepo.TailoredRepositoryInterface(&mrepo.TailoredRepository{})
	id, err := TailoredRepo.ReplaceTailored(userId, jobId, cur.Id, out.Markdown, out.Changes, pdfPath)
	if err != nil {
		return nil, err
	}
	JobRepo.MarkJobTailored(userId, jobId)
	return TailoredRepo.GetTailoredByid(userId, id)
}

// TailoredForJob returns the job's résumé, creating it automatically the first time.
func (s *TailorService) TailoredForJob(userId, jobId int64) (*models.Tailored, error) {
	TailoredRepo := mrepo.TailoredRepositoryInterface(&mrepo.TailoredRepository{})
	if id, err := TailoredRepo.GetTailoredIdForJob(userId, jobId); err == nil {
		return TailoredRepo.GetTailoredByid(userId, id)
	}
	return s.TailorResume(userId, jobId)
}

// UpdateTailored saves your edits to a job-specific résumé and regenerates the PDF.
func (s *TailorService) UpdateTailored(userId, id int64, content string) (*models.Tailored, error) {
	TailoredRepo := mrepo.TailoredRepositoryInterface(&mrepo.TailoredRepository{})
	t, err := TailoredRepo.GetTailoredByid(userId, id)
	if err != nil {
		return nil, err
	}
	if err := resume.RenderPDF(content, t.PDFPath); err != nil {
		return nil, err
	}
	if err := TailoredRepo.UpdateTailoredContent(userId, id, content); err != nil {
		return nil, err
	}
	return TailoredRepo.GetTailoredByid(userId, id)
}
