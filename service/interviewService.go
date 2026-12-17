package service

import (
	"errors"

	"hireboat/interview"
	mrepo "hireboat/repo/masters"
	"hireboat/utils"
)

type InterviewServiceInterface interface {
	GenerateInterviewPrep(userId, jobId int64) (int64, error)
}

// InterviewService builds likely interview questions with answers for a job.
type InterviewService struct {
}

func (s *InterviewService) GenerateInterviewPrep(userId, jobId int64) (int64, error) {
	JobRepo := mrepo.JobRepositoryInterface(&mrepo.JobRepository{})
	job, err := JobRepo.GetJobByid(userId, jobId)
	if err != nil {
		return 0, errors.New("job not found")
	}
	var skills []string
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	if cur, err := ResumeRepo.GetCurrentResume(userId); err == nil {
		skills = cur.Skills
	}
	prep := interview.Build(job.Company, job.Title, job.Description, skills)

	InterviewRepo := mrepo.InterviewRepositoryInterface(&mrepo.InterviewRepository{})
	return InterviewRepo.ReplaceInterviewPrep(userId, jobId, job.Company, job.Title, utils.ToJSON(prep))
}
