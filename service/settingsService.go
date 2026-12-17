package service

import (
	"strings"

	"hireboat/config"
	"hireboat/models"
	mrepo "hireboat/repo/masters"
	"hireboat/resume"
)

type SettingsServiceInterface interface {
	GetSettings(userId int64) (*models.Settings, error)
	SaveSettings(userId int64, st *models.Settings) error
	GetProfile(userId int64) (*models.Profile, error)
}

type SettingsService struct {
}

// GetSettings returns your settings plus job titles suggested from your résumé.
func (s *SettingsService) GetSettings(userId int64) (*models.Settings, error) {
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	if cur, err := ResumeRepo.GetCurrentResume(userId); err == nil {
		st.SuggestedTitles = resume.SuggestTitles(cur.Skills)
	}
	return st, nil
}

// SaveSettings cleans up the values (trims text, sensible follow-up days) and saves them.
func (s *SettingsService) SaveSettings(userId int64, st *models.Settings) error {
	st.FullName = strings.TrimSpace(st.FullName)
	st.Email = strings.TrimSpace(st.Email)
	st.Phone = strings.TrimSpace(st.Phone)
	st.LinkedInURL = strings.TrimSpace(st.LinkedInURL)
	if st.FollowupDays1 <= 0 {
		st.FollowupDays1 = 7
	}
	if st.FollowupDays2 <= st.FollowupDays1 {
		st.FollowupDays2 = st.FollowupDays1 + 7
	}
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	return SettingsRepo.UpdateSettings(userId, st)
}

// GetProfile is shown in the sidebar and decides whether to show the Welcome (upload) screen.
func (s *SettingsService) GetProfile(userId int64) (*models.Profile, error) {
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	SearchService := SearchServiceInterface(&SearchService{})

	return &models.Profile{
		Name:      st.FullName,
		Email:     st.Email,
		HasResume: ResumeRepo.CountResumes(userId) > 0,
		Features: models.Features{
			JobSources:     SearchService.SourceNames(),
			Schedule:       models.Schedule{Morning: cfg.MorningCron, Evening: cfg.EveningCron, Timezone: cfg.Timezone},
			MatchThreshold: cfg.MatchThreshold,
			Country:        cfg.Country,
		},
	}, nil
}
