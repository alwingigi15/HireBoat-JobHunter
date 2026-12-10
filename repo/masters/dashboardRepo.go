package repo

import (
	"log"

	"hireboat/config"
	"hireboat/models"
	"hireboat/utils"
)

type DashboardRepositoryInterface interface {
	Count(query string, args ...any) int
	FetchCountsByDay(query string, args ...any) map[string]int
	FetchBreakdown(query string) []models.NameValue
	FetchTopMatches(onlyCountry bool) []models.TopMatch
}

// DashboardRepository runs the counting queries of the dashboard.
// found_at is stored in UTC: queries use date(found_at, <your time-zone offset>) to count by your local day.
type DashboardRepository struct {
}

// Count runs a SELECT COUNT(*) query (the user id is always the first argument).
func (r *DashboardRepository) Count(query string, args ...any) int {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0
	}
	var n int
	myDb.QueryRow(query, append([]any{config.LocalUserID}, args...)...).Scan(&n)
	return n
}

// FetchCountsByDay runs a "SELECT day, COUNT(*) … GROUP BY day" query.
func (r *DashboardRepository) FetchCountsByDay(query string, args ...any) map[string]int {
	out := map[string]int{}
	myDb, err := config.DbConnection()
	if err != nil {
		return out
	}
	rows, err := myDb.Query(query, append([]any{config.LocalUserID}, args...)...)
	if err != nil {
		log.Println("Error fetching daily counts:", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var day string
		var n int
		rows.Scan(&day, &n)
		out[day] = n
	}
	return out
}

// FetchBreakdown runs a "SELECT name, COUNT(*) … GROUP BY name" query.
func (r *DashboardRepository) FetchBreakdown(query string) []models.NameValue {
	out := []models.NameValue{}
	myDb, err := config.DbConnection()
	if err != nil {
		return out
	}
	rows, err := myDb.Query(query, config.LocalUserID)
	if err != nil {
		log.Println("Error fetching breakdown:", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var nv models.NameValue
		rows.Scan(&nv.Name, &nv.Value)
		out = append(out, nv)
	}
	return out
}

// FetchTopMatches returns the 6 best new matches (newest day first).
func (r *DashboardRepository) FetchTopMatches(onlyCountry bool) []models.TopMatch {
	out := []models.TopMatch{}
	myDb, err := config.DbConnection()
	if err != nil {
		return out
	}
	query := `SELECT id, title, company, location, source, match_score, status FROM jobs
		WHERE user_id = ? AND status IN ('new', 'tailored') AND (in_country <> 0 OR ? = 0)
		ORDER BY date(found_at) DESC, match_score DESC LIMIT 6`
	rows, err := myDb.Query(query, config.LocalUserID, utils.BoolToInt(onlyCountry))
	if err != nil {
		log.Println("Error fetching top matches:", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var m models.TopMatch
		rows.Scan(&m.Id, &m.Title, &m.Company, &m.Location, &m.Source, &m.MatchScore, &m.Status)
		out = append(out, m)
	}
	return out
}
