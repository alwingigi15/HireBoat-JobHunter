package repo

import (
	"log"

	"hireboat/config"
	"hireboat/models"
	"hireboat/utils"
)

type ResumeRepositoryInterface interface {
	FetchResumes() ([]*models.Resume, error)
	GetCurrentResume() (*models.Resume, error)
	GetResumeByid(int64) (*models.Resume, error)
	CountResumes() int
	AddNewResumeVersion(filename, filePath, content string, skills []string, note string) error
	ActivateResume(int64) (bool, error)
}

type ResumeRepository struct {
}

// FetchResumes lists every version of your master résumé (newest first, without the text).
func (r *ResumeRepository) FetchResumes() ([]*models.Resume, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	query := `SELECT id, version, filename, file_path, skills, note, is_current, created_at FROM resumes WHERE user_id = ? ORDER BY version DESC`
	rows, err := myDb.Query(query, config.LocalUserID)
	if err != nil {
		log.Println("Error fetching resumes:", err)
		return nil, err
	}
	defer rows.Close()

	resumes := []*models.Resume{}
	for rows.Next() {
		var res models.Resume
		var skills string
		var current int
		if err := rows.Scan(&res.Id, &res.Version, &res.Filename, &res.FilePath, &skills, &res.Note, &current, &res.CreatedAt); err != nil {
			log.Println("Error scanning resume:", err)
			continue
		}
		res.Skills, res.IsCurrent, res.HasFile = utils.FromJSONList(skills), current == 1, res.FilePath != ""
		resumes = append(resumes, &res)
	}
	return resumes, nil
}

func (r *ResumeRepository) GetCurrentResume() (*models.Resume, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var res models.Resume
	var skills string
	query := `SELECT id, version, filename, file_path, content, skills, note, created_at FROM resumes
		WHERE user_id = ? AND is_current = 1 ORDER BY id DESC LIMIT 1`
	err = myDb.QueryRow(query, config.LocalUserID).Scan(&res.Id, &res.Version, &res.Filename, &res.FilePath, &res.Content, &skills, &res.Note, &res.CreatedAt)
	if err != nil {
		return nil, err
	}
	res.Skills, res.IsCurrent, res.HasFile = utils.FromJSONList(skills), true, res.FilePath != ""
	return &res, nil
}

func (r *ResumeRepository) GetResumeByid(id int64) (*models.Resume, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var res models.Resume
	query := `SELECT id, file_path, filename, content FROM resumes WHERE id = ? AND user_id = ?`
	err = myDb.QueryRow(query, id, config.LocalUserID).Scan(&res.Id, &res.FilePath, &res.Filename, &res.Content)
	if err != nil {
		return nil, err
	}
	res.HasFile = res.FilePath != ""
	return &res, nil
}

func (r *ResumeRepository) CountResumes() int {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0
	}
	var count int
	myDb.QueryRow(`SELECT COUNT(*) FROM resumes WHERE user_id = ?`, config.LocalUserID).Scan(&count)
	return count
}

// AddNewResumeVersion stores a new version and makes it the current one.
func (r *ResumeRepository) AddNewResumeVersion(filename, filePath, content string, skills []string, note string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}

	var version int
	myDb.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM resumes WHERE user_id = ?`, config.LocalUserID).Scan(&version)

	tx, err := myDb.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE resumes SET is_current = 0 WHERE user_id = ?`, config.LocalUserID); err != nil {
		log.Println("Error updating resumes:", err)
		return err
	}
	query := `INSERT INTO resumes (user_id, version, filename, file_path, content, skills, note, is_current) VALUES (?, ?, ?, ?, ?, ?, ?, 1)`
	if _, err := tx.Exec(query, config.LocalUserID, version, filename, filePath, content, utils.ToJSON(skills), note); err != nil {
		log.Println("Error inserting resume:", err)
		return err
	}
	return tx.Commit()
}

// ActivateResume makes an older version the current one. Returns false if it doesn't exist.
func (r *ResumeRepository) ActivateResume(id int64) (bool, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return false, err
	}

	var exists int
	myDb.QueryRow(`SELECT COUNT(*) FROM resumes WHERE id = ? AND user_id = ?`, id, config.LocalUserID).Scan(&exists)
	if exists == 0 {
		return false, nil
	}
	if _, err := myDb.Exec(`UPDATE resumes SET is_current = (id = ?) WHERE user_id = ?`, id, config.LocalUserID); err != nil {
		log.Println("Error activating resume:", err)
		return false, err
	}
	return true, nil
}
