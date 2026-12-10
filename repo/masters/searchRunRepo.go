package repo

import (
	"log"
	"strings"

	"hireboat/config"
	"hireboat/models"
)

type SearchRunRepositoryInterface interface {
	AddNewSearchRun(trigger string) (int64, error)
	FinishSearchRun(id int64, res *models.SearchResult)
	FetchSearchRuns() ([]*models.SearchRun, error)
	GetLastSearchRun() (*models.LastSearch, error)
}

type SearchRunRepository struct {
}

func (r *SearchRunRepository) AddNewSearchRun(trigger string) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}
	res, err := myDb.Exec(`INSERT INTO search_runs (user_id, trigger) VALUES (?, ?)`, config.LocalUserID, trigger)
	if err != nil {
		log.Println("Error inserting search run:", err)
		return 0, err
	}
	return res.LastInsertId()
}

func (r *SearchRunRepository) FinishSearchRun(id int64, res *models.SearchResult) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	query := `UPDATE search_runs SET finished_at = CURRENT_TIMESTAMP, found = ?, matched = ?, new_jobs = ?, errors = ? WHERE id = ?`
	myDb.Exec(query, res.Found, res.Matched, res.New, strings.Join(res.Errors, "\n"), id)
}

// FetchSearchRuns returns the last 20 searches.
func (r *SearchRunRepository) FetchSearchRuns() ([]*models.SearchRun, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	query := `SELECT id, trigger, started_at, COALESCE(finished_at, ''), found, matched, new_jobs, errors FROM search_runs
		WHERE user_id = ? ORDER BY id DESC LIMIT 20`
	rows, err := myDb.Query(query, config.LocalUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := []*models.SearchRun{}
	for rows.Next() {
		var run models.SearchRun
		rows.Scan(&run.Id, &run.Trigger, &run.StartedAt, &run.FinishedAt, &run.Found, &run.Matched, &run.NewJobs, &run.Errors)
		runs = append(runs, &run)
	}
	return runs, nil
}

func (r *SearchRunRepository) GetLastSearchRun() (*models.LastSearch, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return nil, err
	}
	var last models.LastSearch
	err = myDb.QueryRow(`SELECT trigger, started_at, found, new_jobs FROM search_runs WHERE user_id = ? ORDER BY id DESC LIMIT 1`, config.LocalUserID).
		Scan(&last.Trigger, &last.StartedAt, &last.Found, &last.NewJobs)
	if err != nil {
		return nil, err
	}
	return &last, nil
}
