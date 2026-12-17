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
	FetchBreakdown(query string, args ...any) []models.NameValue
	FetchTopMatches(userId int64, onlyCountry bool) []models.TopMatch
}

// DashboardRepository runs the counting queries of the dashboard.
// found_at is stored in UTC: queries shift it by your time-zone offset to count by your local day.
// Every query gets the user id as $1.
type DashboardRepository struct {
}

// Count runs a SELECT COUNT(*) query.
func (r *DashboardRepository) Count(query string, args ...any) int {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0
	}
	var n int
	if err := myDb.QueryRow(query, args...).Scan(&n); err != nil {
		log.Println("Error counting:", err)
	}
	return n
}

// FetchCountsByDay runs a "SELECT day, COUNT(*) … GROUP BY day" query.
func (r *DashboardRepository) FetchCountsByDay(query string, args ...any) map[string]int {
	out := map[string]int{}
	myDb, err := config.DbConnection()
	if err != nil {
		return out
	}
	rows, err := myDb.Query(query, args...)
	if err != nil {
		log.Println("Error fetching daily counts:", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var day string
		var n int
		if rows.Scan(&day, &n) == nil {
			out[day] = n
		}
	}
	return out
}

// FetchBreakdown runs a "SELECT name, COUNT(*) … GROUP BY name" query.
func (r *DashboardRepository) FetchBreakdown(query string, args ...any) []models.NameValue {
	out := []models.NameValue{}
	myDb, err := config.DbConnection()
	if err != nil {
		return out
	}
	rows, err := myDb.Query(query, args...)
	if err != nil {
		log.Println("Error fetching breakdown:", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var nv models.NameValue
		if rows.Scan(&nv.Name, &nv.Value) == nil {
			out = append(out, nv)
		}
	}
	return out
}

// FetchTopMatches returns the 6 best new matches (newest day first).
func (r *DashboardRepository) FetchTopMatches(userId int64, onlyCountry bool) []models.TopMatch {
	out := []models.TopMatch{}
	myDb, err := config.DbConnection()
	if err != nil {
		return out
	}
	query := `SELECT id, title, company, location, source, match_score, status FROM jobs
		WHERE user_id = $1 AND status IN ('new', 'tailored') AND (in_country <> 0 OR $2 = 0)
		ORDER BY found_at::date DESC, match_score DESC LIMIT 6`
	rows, err := myDb.Query(query, userId, utils.BoolToInt(onlyCountry))
	if err != nil {
		log.Println("Error fetching top matches:", err)
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var m models.TopMatch
		if rows.Scan(&m.Id, &m.Title, &m.Company, &m.Location, &m.Source, &m.MatchScore, &m.Status) == nil {
			out = append(out, m)
		}
	}
	return out
}
