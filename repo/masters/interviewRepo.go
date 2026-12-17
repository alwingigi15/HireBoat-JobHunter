package repo

import (
	"database/sql"
	"encoding/json"
	"log"

	"hireboat/config"
	"hireboat/models"
)

type InterviewRepositoryInterface interface {
	FetchInterviewPreps(userId int64) ([]*models.InterviewPrepSummary, error)
	GetInterviewPrepByid(userId, id int64) (*models.InterviewPrep, error)
	ReplaceInterviewPrep(userId, jobId int64, company, role, content string) (int64, error)
	DeleteInterviewPrep(userId, id int64) error
}

type InterviewRepository struct {
}

func (r *InterviewRepository) FetchInterviewPreps(userId int64) ([]*models.InterviewPrepSummary, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	query := `SELECT p.id, p.job_id, p.company, p.role, ` + ts("p.created_at") + `, COALESCE(j.status, ''),
		COALESCE(json_array_length(p.content::json -> 'questions'), 0)
		FROM interview_preps p LEFT JOIN jobs j ON j.id = p.job_id WHERE p.user_id = $1 ORDER BY lower(p.company), p.id DESC`
	rows, err := myDb.Query(query, userId)
	if err != nil {
		log.Println("Error fetching interview preps:", err)
		return nil, err
	}
	defer rows.Close()

	preps := []*models.InterviewPrepSummary{}
	for rows.Next() {
		var p models.InterviewPrepSummary
		var jobId, count sql.NullInt64
		if err := rows.Scan(&p.Id, &jobId, &p.Company, &p.Role, &p.CreatedAt, &p.JobStatus, &count); err != nil {
			log.Println("Error scanning interview prep:", err)
			continue
		}
		p.JobId, p.QuestionCount = jobId.Int64, count.Int64
		preps = append(preps, &p)
	}
	return preps, rows.Err()
}

func (r *InterviewRepository) GetInterviewPrepByid(userId, id int64) (*models.InterviewPrep, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var p models.InterviewPrep
	var jobId sql.NullInt64
	var content string
	query := `SELECT id, job_id, company, role, content, ` + ts("created_at") + ` FROM interview_preps WHERE id = $1 AND user_id = $2`
	err = myDb.QueryRow(query, id, userId).Scan(&p.Id, &jobId, &p.Company, &p.Role, &content, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	p.JobId, p.Content = jobId.Int64, json.RawMessage(content)
	return &p, nil
}

// ReplaceInterviewPrep deletes the job's old questions and saves the new ones.
func (r *InterviewRepository) ReplaceInterviewPrep(userId, jobId int64, company, role, content string) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}
	tx, err := myDb.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM interview_preps WHERE user_id = $1 AND job_id = $2`, userId, jobId); err != nil {
		return 0, err
	}
	var id int64
	query := `INSERT INTO interview_preps (user_id, job_id, company, role, content) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	if err := tx.QueryRow(query, userId, jobId, company, role, content).Scan(&id); err != nil {
		log.Println("Error inserting interview prep:", err)
		return 0, err
	}
	return id, tx.Commit()
}

func (r *InterviewRepository) DeleteInterviewPrep(userId, id int64) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`DELETE FROM interview_preps WHERE id = $1 AND user_id = $2`, id, userId)
	return err
}
