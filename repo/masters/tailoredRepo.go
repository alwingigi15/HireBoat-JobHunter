package repo

import (
	"log"
	"strings"

	"hireboat/config"
	"hireboat/models"
)

type TailoredRepositoryInterface interface {
	GetTailoredByid(userId, id int64) (*models.Tailored, error)
	GetTailoredIdForJob(userId, jobId int64) (int64, error)
	GetTailoredContentForJob(userId, jobId int64) string
	ReplaceTailored(userId, jobId, baseResumeId int64, content string, changes []string, pdfPath string) (int64, error)
	UpdateTailoredContent(userId, id int64, content string) error
}

type TailoredRepository struct {
}

func (r *TailoredRepository) GetTailoredByid(userId, id int64) (*models.Tailored, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var t models.Tailored
	var changes string
	query := `SELECT id, job_id, content, changes, ` + ts("created_at") + `, pdf_path FROM tailored_resumes WHERE id = $1 AND user_id = $2`
	err = myDb.QueryRow(query, id, userId).Scan(&t.Id, &t.JobId, &t.Content, &changes, &t.CreatedAt, &t.PDFPath)
	if err != nil {
		return nil, err
	}
	t.Changes = []string{}
	for _, c := range strings.Split(changes, "\n") {
		if c = strings.TrimSpace(c); c != "" {
			t.Changes = append(t.Changes, c)
		}
	}
	return &t, nil
}

// GetTailoredIdForJob returns the latest résumé made for the job.
func (r *TailoredRepository) GetTailoredIdForJob(userId, jobId int64) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return 0, err
	}
	var id int64
	err = myDb.QueryRow(`SELECT id FROM tailored_resumes WHERE job_id = $1 AND user_id = $2 ORDER BY id DESC LIMIT 1`, jobId, userId).Scan(&id)
	return id, err
}

// GetTailoredContentForJob returns the text of the job's résumé ("" if there is none yet).
func (r *TailoredRepository) GetTailoredContentForJob(userId, jobId int64) string {
	myDb, err := config.DbConnection()
	if err != nil {
		return ""
	}
	var content string
	myDb.QueryRow(`SELECT content FROM tailored_resumes WHERE user_id = $1 AND job_id = $2 ORDER BY id DESC LIMIT 1`, userId, jobId).Scan(&content)
	return content
}

// ReplaceTailored deletes the job's old résumé and saves the new one.
func (r *TailoredRepository) ReplaceTailored(userId, jobId, baseResumeId int64, content string, changes []string, pdfPath string) (int64, error) {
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

	if _, err := tx.Exec(`DELETE FROM tailored_resumes WHERE user_id = $1 AND job_id = $2`, userId, jobId); err != nil {
		return 0, err
	}
	var id int64
	query := `INSERT INTO tailored_resumes (user_id, job_id, base_resume_id, content, changes, pdf_path) VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`
	if err := tx.QueryRow(query, userId, jobId, baseResumeId, content, strings.Join(changes, "\n"), pdfPath).Scan(&id); err != nil {
		log.Println("Error inserting tailored resume:", err)
		return 0, err
	}
	return id, tx.Commit()
}

func (r *TailoredRepository) UpdateTailoredContent(userId, id int64, content string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`UPDATE tailored_resumes SET content = $1 WHERE id = $2 AND user_id = $3`, content, id, userId)
	return err
}
