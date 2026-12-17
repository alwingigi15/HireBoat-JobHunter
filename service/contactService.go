package service

import (
	"context"
	"errors"
	"strings"

	"hireboat/contacts"
	"hireboat/models"
	mrepo "hireboat/repo/masters"
)

type ContactServiceInterface interface {
	FindContacts(ctx context.Context, userId, jobId int64, force bool) (*models.CompanyContacts, error)
}

// ContactService finds the company's official website, HR emails and LinkedIn page for a job.
type ContactService struct {
}

// FindContacts searches the job post and the company website. Results are saved on the job;
// other jobs from the same company reuse them unless force is set ("Search again").
func (s *ContactService) FindContacts(ctx context.Context, userId, jobId int64, force bool) (*models.CompanyContacts, error) {
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	job, err := JobRepo.GetJobByid(userId, jobId)
	if err != nil {
		return nil, errors.New("job not found")
	}
	saved := JobRepo.GetJobContacts(userId, jobId) // website / LinkedIn you may have typed yourself

	// Same company already looked up for another job? Reuse it (saves time, same answer).
	if !force {
		if found, err := JobRepo.GetCompanyContacts(userId, jobId, job.Company); err == nil {
			// keep emails from this job's own post at the top
			found.Emails = mergeEmails(contacts.FromPost(job.ApplyEmail, job.Description), found.Emails)
			if saved.LinkedIn != "" {
				found.LinkedIn = saved.LinkedIn
			}
			return s.saveContacts(userId, JobRepo, jobId, found)
		}
	}

	res := contacts.Find(ctx, contacts.Input{
		Company: job.Company, Website: saved.Website, LinkedIn: saved.LinkedIn,
		JobURL: job.URL, Description: job.Description, ApplyEmail: job.ApplyEmail,
	})
	return s.saveContacts(userId, JobRepo, jobId, &models.CompanyContacts{Website: res.Website, LinkedIn: res.LinkedIn, Emails: res.Emails, Notes: res.Notes})
}

func (s *ContactService) saveContacts(userId int64, JobRepo mrepo.JobRepositoryInterface, jobId int64, c *models.CompanyContacts) (*models.CompanyContacts, error) {
	if c.Emails == nil {
		c.Emails = []models.ContactEmail{}
	}
	if c.Notes == nil {
		c.Notes = []string{}
	}
	if err := JobRepo.SaveJobContacts(userId, jobId, c); err != nil {
		return nil, err
	}
	c.Checked = true
	return c, nil
}

func mergeEmails(first, rest []models.ContactEmail) []models.ContactEmail {
	seen := map[string]bool{}
	out := []models.ContactEmail{}
	for _, e := range append(append([]models.ContactEmail{}, first...), rest...) {
		if !seen[e.Address] {
			seen[e.Address] = true
			out = append(out, e)
		}
	}
	return out
}

// NormalizeURL adds https:// to "acme.com" style input.
func NormalizeURL(u string) string {
	u = strings.TrimSpace(u)
	if u != "" && !strings.Contains(u, "://") {
		u = "https://" + u
	}
	return u
}
