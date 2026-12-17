package service

import (
	"fmt"
	"time"

	"hireboat/config"
	"hireboat/models"
	mrepo "hireboat/repo/masters"
)

type DashboardServiceInterface interface {
	GetDashboard(userId int64) (*models.Dashboard, error)
}

// DashboardService collects everything the dashboard page shows in one call.
type DashboardService struct {
}

func (s *DashboardService) GetDashboard(userId int64) (*models.Dashboard, error) {
	SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
	st, err := SettingsRepo.GetSettings(userId)
	if err != nil {
		return nil, err
	}
	DashboardRepo := mrepo.DashboardRepositoryInterface(&mrepo.DashboardRepository{})

	now := time.Now().In(config.Location())
	today := now.Format("2006-01-02")
	_, offSec := now.Zone()
	// found_at is stored in UTC → shift it to your local day ("YYYY-MM-DD")
	foundDay := fmt.Sprintf(`to_char(found_at + interval '%d minutes', 'YYYY-MM-DD')`, offSec/60)

	// Week boundaries (weeks start on Monday).
	weekday := (int(now.Weekday()) + 6) % 7
	thisWeek := now.AddDate(0, 0, -weekday).Format("2006-01-02")
	lastWeek := now.AddDate(0, 0, -weekday-7).Format("2006-01-02")

	// every query: $1 = your user id
	count := DashboardRepo.Count
	totals := models.DashboardTotals{
		JobsFound:        count(`SELECT COUNT(*) FROM jobs WHERE user_id = $1`, userId),
		JobsFoundToday:   count(`SELECT COUNT(*) FROM jobs WHERE user_id = $1 AND `+foundDay+` = $2`, userId, today),
		AppliedTotal:     count(`SELECT COUNT(*) FROM applications WHERE user_id = $1`, userId),
		AppliedToday:     count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND applied_date = $2`, userId, today),
		AppliedThisWeek:  count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND applied_date >= $2`, userId, thisWeek),
		AppliedLastWeek:  count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND applied_date >= $2 AND applied_date < $3`, userId, lastWeek, thisWeek),
		FoundThisWeek:    count(`SELECT COUNT(*) FROM jobs WHERE user_id = $1 AND `+foundDay+` >= $2`, userId, thisWeek),
		FoundLastWeek:    count(`SELECT COUNT(*) FROM jobs WHERE user_id = $1 AND `+foundDay+` >= $2 AND `+foundDay+` < $3`, userId, lastWeek, thisWeek),
		Responses:        count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND status IN ('responded', 'interview', 'offer', 'rejected')`, userId),
		Interviews:       count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND status IN ('interview', 'offer')`, userId),
		Offers:           count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND status = 'offer'`, userId),
		TailoredResumes:  count(`SELECT COUNT(*) FROM tailored_resumes WHERE user_id = $1`, userId),
		InterviewPreps:   count(`SELECT COUNT(*) FROM interview_preps WHERE user_id = $1`, userId),
		AwaitingResponse: count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND status = 'applied'`, userId),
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
	appliedByDay := DashboardRepo.FetchCountsByDay(`SELECT applied_date, COUNT(*) FROM applications WHERE user_id = $1 AND applied_date >= $2 GROUP BY applied_date`, userId, start)
	foundByDay := DashboardRepo.FetchCountsByDay(`SELECT `+foundDay+` d, COUNT(*) FROM jobs WHERE user_id = $1 AND `+foundDay+` >= $2 GROUP BY d`, userId, start)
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
			Applied:    count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND applied_date >= $2 AND applied_date < $3`, userId, from, to),
			Found:      count(`SELECT COUNT(*) FROM jobs WHERE user_id = $1 AND `+foundDay+` >= $2 AND `+foundDay+` < $3`, userId, from, to),
			Interviews: count(`SELECT COUNT(*) FROM applications WHERE user_id = $1 AND status IN ('interview', 'offer') AND applied_date >= $2 AND applied_date < $3`, userId, from, to),
		})
	}

	// Follow-ups: applications with no response for ≥ 1 week / ≥ 2 weeks.
	oneWeek, twoWeeks := []models.FollowupCandidate{}, []models.FollowupCandidate{}
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	if waiting, err := ApplicationRepo.FetchAwaitingApplications(userId); err == nil {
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
	due, _ := ApplicationService.FollowupDue(userId)

	SearchRunRepo := mrepo.SearchRunRepositoryInterface(&mrepo.SearchRunRepository{})
	lastSearch, _ := SearchRunRepo.GetLastSearchRun(userId)

	return &models.Dashboard{
		Totals:          totals,
		Daily:           daily,
		Weekly:          weekly,
		StatusBreakdown: DashboardRepo.FetchBreakdown(`SELECT status, COUNT(*) FROM applications WHERE user_id = $1 GROUP BY status ORDER BY COUNT(*) DESC`, userId),
		SourceBreakdown: DashboardRepo.FetchBreakdown(`SELECT source, COUNT(*) FROM jobs WHERE user_id = $1 GROUP BY source ORDER BY COUNT(*) DESC`, userId),
		Followups1Week:  oneWeek,
		Followups2Weeks: twoWeeks,
		FollowupsDue:    len(due),
		FollowupDays:    []int{st.FollowupDays1, st.FollowupDays2},
		TopMatches:      DashboardRepo.FetchTopMatches(userId, st.OnlyCountry),
		LastSearch:      lastSearch,
	}, nil
}
