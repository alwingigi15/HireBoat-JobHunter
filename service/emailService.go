package service

import (
	"errors"
	"fmt"
	"strings"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	"hireboat/resume"
)

type EmailServiceInterface interface {
	ApplicationEmail(userId, jobId int64, resumeText string) (*models.EmailText, error)
	FollowupEmail(userId, applicationId int64) (*models.EmailText, error)
}

// EmailService writes ready-to-copy email texts (no AI, no sending). You copy them into Gmail/Outlook,
// attach your job-specific résumé PDF and send them yourself.
type EmailService struct {
}

func signature(st *models.Settings) string {
	if strings.TrimSpace(st.Signature) != "" {
		return strings.TrimSpace(st.Signature)
	}
	var lines []string
	for _, v := range []string{st.FullName, st.Phone, st.Email, st.LinkedInURL} {
		if strings.TrimSpace(v) != "" {
			lines = append(lines, strings.TrimSpace(v))
		}
	}
	if len(lines) == 0 {
		return "[Your name]"
	}
	return strings.Join(lines, "\n")
}

// nice: ["Go", "Docker", "AWS"] → "Go, Docker and AWS".
func nice(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// ApplicationEmail writes the application email from the résumé you'll attach, so the email always matches it:
// resumeText (unsaved edits) if given, else the saved résumé for this job, else your master résumé.
func (s *EmailService) ApplicationEmail(userId, jobId int64, resumeText string) (*models.EmailText, error) {
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	job, err := JobRepo.GetJobByid(userId, jobId)
	if err != nil {
		return nil, errors.New("job not found")
	}
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(resumeText) == "" {
		TailoredRepo := mrepo.TailoredRepositoryInterface(&mrepo.TailoredRepository{})
		resumeText = TailoredRepo.GetTailoredContentForJob(userId, jobId)
	}
	if strings.TrimSpace(resumeText) == "" {
		ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
		if cur, err := ResumeRepo.GetCurrentResume(userId); err == nil {
			resumeText = cur.Content
		}
	}

	// skills the job mentions most, that your résumé shows
	have := map[string]bool{}
	for _, skill := range resume.DetectSkills(resumeText) {
		have[strings.ToLower(skill)] = true
	}
	var matched []string
	for _, skill := range resume.OrderedSkills(job.Title + "\n" + job.Description) {
		if have[strings.ToLower(skill)] {
			matched = append(matched, skill)
		}
	}
	if len(matched) > 4 {
		matched = matched[:4]
	}
	highlights := resume.Highlights(resumeText, job.Title, job.Description, 3)

	name := st.FullName
	if name == "" {
		name = "[Your name]"
	}
	var b strings.Builder
	b.WriteString("Dear Hiring Manager,\n\n")
	fmt.Fprintf(&b, "I am writing to apply for the %s position at %s", job.Title, job.Company)
	if job.Source != "" && job.Source != "Manual" {
		fmt.Fprintf(&b, ", which I came across on %s", job.Source)
	}
	b.WriteString(".\n\n")
	switch {
	case st.ExperienceYears > 0 && len(matched) > 0:
		fmt.Fprintf(&b, "I have %d+ years of experience working with %s, which closely matches the requirements of this role. ", st.ExperienceYears, nice(matched))
	case len(matched) > 0:
		fmt.Fprintf(&b, "I have hands-on experience with %s, which closely matches the requirements of this role. ", nice(matched))
	default:
		b.WriteString("I believe my skills and experience are a strong fit for the requirements of this role. ")
	}
	fmt.Fprintf(&b, "I am confident I can contribute to your team and would be glad to bring my skills to %s.\n\n", job.Company)
	if len(highlights) > 0 {
		b.WriteString("A few highlights from my résumé that are relevant to this role:\n")
		for _, h := range highlights {
			b.WriteString("• " + h + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("Please find my résumé attached for your review. I would welcome the opportunity to discuss how I can add value to your team.\n\n")
	b.WriteString("Thank you for your time and consideration.\n\n")
	b.WriteString("Best regards,\n" + signature(st))

	return &models.EmailText{To: job.ApplyEmail, Subject: fmt.Sprintf("Application for %s – %s", job.Title, name), Body: b.String()}, nil
}

// FollowupEmail writes the 1st or 2nd follow-up email for an application without a reply.
func (s *EmailService) FollowupEmail(userId, applicationId int64) (*models.EmailText, error) {
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	app, err := ApplicationRepo.GetApplicationByid(userId, applicationId)
	if err != nil {
		return nil, errors.New("application not found")
	}
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	name := st.FullName
	if name == "" {
		name = "[Your name]"
	}
	role := app.Role
	if role == "" {
		role = "the open position"
	}

	var body string
	if app.FollowupCount == 0 {
		body = fmt.Sprintf("Dear Hiring Manager,\n\n"+
			"I hope you are doing well. I am writing to follow up on my application for the %s role at %s, which I submitted on %s.\n\n"+
			"I remain very interested in this opportunity and believe my experience would allow me to contribute to your team from day one. "+
			"I would be grateful for any update on the status of my application or the next steps in the hiring process.\n\n"+
			"Thank you for your time, and I look forward to hearing from you.\n\n"+
			"Best regards,\n%s", role, app.Company, app.AppliedDate, signature(st))
	} else {
		body = fmt.Sprintf("Dear Hiring Manager,\n\n"+
			"I understand you are busy, so I will keep this brief. I wanted to check in once more about my application for the %s role at %s (applied on %s).\n\n"+
			"I am still very keen on the position and happy to share any additional information you may need.\n\n"+
			"Thank you again for your consideration.\n\n"+
			"Best regards,\n%s", role, app.Company, app.AppliedDate, signature(st))
	}
	return &models.EmailText{To: app.CompanyEmail, Subject: fmt.Sprintf("Follow-up: Application for %s – %s", role, name), Body: body}, nil
}
