package repo

import (
	"log"
	"strings"

	"hireboat/config"
	"hireboat/models"
)

type TailoredRepositoryInterface interface {
	GetTailoredByid(int64) (*models.Tailored, error)
	GetTailoredIdForJob(jobId int64) (int64, error)
	GetTailoredContentForJob(jobId int64) string
	ReplaceTailored(jobId, baseResumeId int64, content string, changes []string, pdfPath string) (int64, error)
	UpdateTailoredContent(id int64, content string) error
}

type TailoredRepository struct {
}

func (r *TailoredRepository) GetTailoredByid(id int64) (*models.Tailored, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var t models.Tailored
	var changes string
	query := `SELECT id, job_id, content, changes, created_at, pdf_path FROM tailored_resumes WHERE id = ? AND user_id = ?`
	err = myDb.QueryRow(query, id, config.LocalUserID).Scan(&t.Id, &t.JobId, &t.Content, &changes, &t.CreatedAt, &t.PDFPath)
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
func (r *TailoredRepository) GetTailoredIdForJob(jobId int64) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return 0, err
	}
	var id int64
	err = myDb.QueryRow(`SELECT id FROM tailored_resumes WHERE job_id = ? AND user_id = ? ORDER BY id DESC LIMIT 1`, jobId, config.LocalUserID).Scan(&id)
	return id, err
}

// GetTailoredContentForJob returns the text of the job's résumé ("" if there is none yet).
func (r *TailoredRepository) GetTailoredContentForJob(jobId int64) string {
	myDb, err := config.DbConnection()
	if err != nil {
		return ""
	}
	var content string
	myDb.QueryRow(`SELECT content FROM tailored_resumes WHERE user_id = ? AND job_id = ? ORDER BY id DESC LIMIT 1`, config.LocalUserID, jobId).Scan(&content)
	return content
}

// ReplaceTailored deletes the job's old résumé and saves the new one.
func (r *TailoredRepository) ReplaceTailored(jobId, baseResumeId int64, content string, changes []string, pdfPath string) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}
	myDb.Exec(`DELETE FROM tailored_resumes WHERE user_id = ? AND job_id = ?`, config.LocalUserID, jobId)

	query := `INSERT INTO tailored_resumes (user_id, job_id, base_resume_id, content, changes, pdf_path) VALUES (?, ?, ?, ?, ?, ?)`
	res, err := myDb.Exec(query, config.LocalUserID, jobId, baseResumeId, content, strings.Join(changes, "\n"), pdfPath)
	if err != nil {
		log.Println("Error inserting tailored resume:", err)
		return 0, err
	}
	return res.LastInsertId()
}

func (r *TailoredRepository) UpdateTailoredContent(id int64, content string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`UPDATE tailored_resumes SET content = ? WHERE id = ?`, content, id)
	return err
}
