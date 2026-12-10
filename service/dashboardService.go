package service

import (
	"fmt"
	"time"

	"hireboat/config"
	"hireboat/models"
	mrepo "hireboat/repo/masters"
)

type DashboardServiceInterface interface {
	GetDashboard() (*models.Dashboard, error)
}

// DashboardService collects everything the dashboard page shows in one call.
type DashboardService struct {
}

func (s *DashboardService) GetDashboard() (*models.Dashboard, error) {
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings()
	if err != nil {
		return nil, err
	}
	DashboardRepo := mrepo.DashboardRepositoryInterface(&mrepo.DashboardRepository{})

	now := time.Now().In(config.Location())
	today := now.Format("2006-01-02")
	_, offSec := now.Zone()
	localTS := fmt.Sprintf("'%+d minutes'", offSec/60) // found_at is stored in UTC → shift to your local day
	foundDay := `date(found_at, ` + localTS + `)`

	// Week boundaries (weeks start on Monday).
	weekday := (int(now.Weekday()) + 6) % 7
	thisWeek := now.AddDate(0, 0, -weekday).Format("2006-01-02")
	lastWeek := now.AddDate(0, 0, -weekday-7).Format("2006-01-02")

	count := DashboardRepo.Count
	totals := models.DashboardTotals{
		JobsFound:        count(`SELECT COUNT(*) FROM jobs WHERE user_id = ?`),
		JobsFoundToday:   count(`SELECT COUNT(*) FROM jobs WHERE user_id = ? AND `+foundDay+` = ?`, today),
		AppliedTotal:     count(`SELECT COUNT(*) FROM applications WHERE user_id = ?`),
		AppliedToday:     count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND applied_date = ?`, today),
		AppliedThisWeek:  count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND applied_date >= ?`, thisWeek),
		AppliedLastWeek:  count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND applied_date >= ? AND applied_date < ?`, lastWeek, thisWeek),
		FoundThisWeek:    count(`SELECT COUNT(*) FROM jobs WHERE user_id = ? AND `+foundDay+` >= ?`, thisWeek),
		FoundLastWeek:    count(`SELECT COUNT(*) FROM jobs WHERE user_id = ? AND `+foundDay+` >= ? AND `+foundDay+` < ?`, lastWeek, thisWeek),
		Responses:        count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND status IN ('responded', 'interview', 'offer', 'rejected')`),
		Interviews:       count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND status IN ('interview', 'offer')`),
		Offers:           count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND status = 'offer'`),
		TailoredResumes:  count(`SELECT COUNT(*) FROM tailored_resumes WHERE user_id = ?`),
		InterviewPreps:   count(`SELECT COUNT(*) FROM interview_preps WHERE user_id = ?`),
		AwaitingResponse: count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND status = 'applied'`),
	}
	if totals.AppliedTotal > 0 {
		applied := float64(totals.AppliedTotal)
		totals.ResponseRate = float64(totals.Responses) / applied
		totals.InterviewRate = float64(totals.Interviews) / applied
		totals.OfferRate = float64(totals.Offers) / applied
	}

	// Daily series: last 30 days.
	daily := make([]models.DashboardDay, 0, 30)
	for i := 29; i >= 0; i-- {
		daily = append(daily, models.DashboardDay{Date: now.AddDate(0, 0, -i).Format("2006-01-02")})
	}
	start := daily[0].Date
	appliedByDay := DashboardRepo.FetchCountsByDay(`SELECT applied_date, COUNT(*) FROM applications WHERE user_id = ? AND applied_date >= ? GROUP BY applied_date`, start)
	foundByDay := DashboardRepo.FetchCountsByDay(`SELECT `+foundDay+` d, COUNT(*) FROM jobs WHERE user_id = ? AND `+foundDay+` >= ? GROUP BY d`, start)
	for i := range daily {
		daily[i].Applied, daily[i].Found = appliedByDay[daily[i].Date], foundByDay[daily[i].Date]
	}

	// Weekly series: last 8 weeks.
	weekly := []models.DashboardWeek{}
	monday := now.AddDate(0, 0, -weekday)
	for i := 7; i >= 0; i-- {
		ws := monday.AddDate(0, 0, -7*i)
		from, to := ws.Format("2006-01-02"), ws.AddDate(0, 0, 7).Format("2006-01-02")
		weekly = append(weekly, models.DashboardWeek{
			WeekStart:  from,
			Label:      ws.Format("02 Jan"),
			Applied:    count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND applied_date >= ? AND applied_date < ?`, from, to),
			Found:      count(`SELECT COUNT(*) FROM jobs WHERE user_id = ? AND `+foundDay+` >= ? AND `+foundDay+` < ?`, from, to),
			Interviews: count(`SELECT COUNT(*) FROM applications WHERE user_id = ? AND status IN ('interview', 'offer') AND applied_date >= ? AND applied_date < ?`, from, to),
		})
	}

	// Follow-ups: applications with no response for ≥ 1 week / ≥ 2 weeks.
	oneWeek, twoWeeks := []models.FollowupCandidate{}, []models.FollowupCandidate{}
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	if waiting, err := ApplicationRepo.FetchAwaitingApplications(); err == nil {
		for _, c := range waiting {
			switch {
			case c.DaysAgo >= st.FollowupDays2:
				twoWeeks = append(twoWeeks, *c)
			case c.DaysAgo >= st.FollowupDays1:
				oneWeek = append(oneWeek, *c)
			}
		}
	}
	ApplicationService := ApplicationServiceInterface(&ApplicationService{})
	due, _ := ApplicationService.FollowupDue()

	SearchRunRepo := mrepo.SearchRunRepositoryInterface(&mrepo.SearchRunRepository{})
	lastSearch, _ := SearchRunRepo.GetLastSearchRun()

	return &models.Dashboard{
		Totals:          totals,
		Daily:           daily,
		Weekly:          weekly,
		StatusBreakdown: DashboardRepo.FetchBreakdown(`SELECT status, COUNT(*) FROM applications WHERE user_id = ? GROUP BY status ORDER BY COUNT(*) DESC`),
		SourceBreakdown: DashboardRepo.FetchBreakdown(`SELECT source, COUNT(*) FROM jobs WHERE user_id = ? GROUP BY source ORDER BY COUNT(*) DESC`),
		Followups1Week:  oneWeek,
		Followups2Weeks: twoWeeks,
		FollowupsDue:    len(due),
		FollowupDays:    []int{st.FollowupDays1, st.FollowupDays2},
		TopMatches:      DashboardRepo.FetchTopMatches(st.OnlyCountry),
		LastSearch:      lastSearch,
	}, nil
}
