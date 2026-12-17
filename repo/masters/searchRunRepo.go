package repo

import (
	"log"
	"strings"

	"hireboat/config"
	"hireboat/models"
)

type SearchRunRepositoryInterface interface {
	AddNewSearchRun(userId int64, trigger string) (int64, error)
	FinishSearchRun(id int64, res *models.SearchResult)
	FetchSearchRuns(userId int64) ([]*models.SearchRun, error)
	GetLastSearchRun(userId int64) (*models.LastSearch, error)
}

type SearchRunRepository struct {
}

func (r *SearchRunRepository) AddNewSearchRun(userId int64, trigger string) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}
	var id int64
	if err := myDb.QueryRow(`INSERT INTO search_runs (user_id, trigger) VALUES ($1, $2) RETURNING id`, userId, trigger).Scan(&id); err != nil {
		log.Println("Error inserting search run:", err)
		return 0, err
	}
	return id, nil
}

func (r *SearchRunRepository) FinishSearchRun(id int64, res *models.SearchResult) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	query := `UPDATE search_runs SET finished_at = (now() AT TIME ZONE 'utc'), found = $1, matched = $2, new_jobs = $3, errors = $4 WHERE id = $5`
	myDb.Exec(query, res.Found, res.Matched, res.New, strings.Join(res.Errors, "\n"), id)
}

// FetchSearchRuns returns the last 20 searches.
func (r *SearchRunRepository) FetchSearchRuns(userId int64) ([]*models.SearchRun, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	query := `SELECT id, trigger, ` + ts("started_at") + `, COALESCE(` + ts("finished_at") + `, ''), found, matched, new_jobs, errors FROM search_runs
		WHERE user_id = $1 ORDER BY id DESC LIMIT 20`
	rows, err := myDb.Query(query, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	runs := []*models.SearchRun{}
	for rows.Next() {
		var run models.SearchRun
		if rows.Scan(&run.Id, &run.Trigger, &run.StartedAt, &run.FinishedAt, &run.Found, &run.Matched, &run.NewJobs, &run.Errors) == nil {
			runs = append(runs, &run)
		}
	}
	return runs, rows.Err()
}

func (r *SearchRunRepository) GetLastSearchRun(userId int64) (*models.LastSearch, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return nil, err
	}
	var last models.LastSearch
	err = myDb.QueryRow(`SELECT trigger, `+ts("started_at")+`, found, new_jobs FROM search_runs WHERE user_id = $1 ORDER BY id DESC LIMIT 1`, userId).
		Scan(&last.Trigger, &last.StartedAt, &last.Found, &last.NewJobs)
	if err != nil {
		return nil, err
	}
	return &last, nil
}
