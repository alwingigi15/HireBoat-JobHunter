package repo

import (
	"log"

	"hireboat/config"
	"hireboat/models"
	"hireboat/utils"
)

type ResumeRepositoryInterface interface {
	FetchResumes(userId int64) ([]*models.Resume, error)
	GetCurrentResume(userId int64) (*models.Resume, error)
	GetResumeByid(userId, id int64) (*models.Resume, error)
	CountResumes(userId int64) int
	AddNewResumeVersion(userId int64, filename, filePath, content string, skills []string, note string) error
	ActivateResume(userId, id int64) (bool, error)
}

type ResumeRepository struct {
}

// ts formats a UTC timestamp column as "YYYY-MM-DD HH:MM:SS" (the format the frontend expects).
func ts(col string) string {
	return "to_char(" + col + ", 'YYYY-MM-DD HH24:MI:SS')"
}

// FetchResumes lists every version of your master résumé (newest first, without the text).
func (r *ResumeRepository) FetchResumes(userId int64) ([]*models.Resume, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	query := `SELECT id, version, filename, file_path, skills, note, is_current, ` + ts("created_at") + ` FROM resumes WHERE user_id = $1 ORDER BY version DESC`
	rows, err := myDb.Query(query, userId)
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
	return resumes, rows.Err()
}

func (r *ResumeRepository) GetCurrentResume(userId int64) (*models.Resume, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var res models.Resume
	var skills string
	query := `SELECT id, version, filename, file_path, content, skills, note, ` + ts("created_at") + ` FROM resumes
		WHERE user_id = $1 AND is_current = 1 ORDER BY id DESC LIMIT 1`
	err = myDb.QueryRow(query, userId).Scan(&res.Id, &res.Version, &res.Filename, &res.FilePath, &res.Content, &skills, &res.Note, &res.CreatedAt)
	if err != nil {
		return nil, err
	}
	res.Skills, res.IsCurrent, res.HasFile = utils.FromJSONList(skills), true, res.FilePath != ""
	return &res, nil
}

func (r *ResumeRepository) GetResumeByid(userId, id int64) (*models.Resume, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var res models.Resume
	query := `SELECT id, file_path, filename, content FROM resumes WHERE id = $1 AND user_id = $2`
	err = myDb.QueryRow(query, id, userId).Scan(&res.Id, &res.FilePath, &res.Filename, &res.Content)
	if err != nil {
		return nil, err
	}
	res.HasFile = res.FilePath != ""
	return &res, nil
}

func (r *ResumeRepository) CountResumes(userId int64) int {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0
	}
	var count int
	myDb.QueryRow(`SELECT COUNT(*) FROM resumes WHERE user_id = $1`, userId).Scan(&count)
	return count
}

// AddNewResumeVersion stores a new version and makes it the current one.
func (r *ResumeRepository) AddNewResumeVersion(userId int64, filename, filePath, content string, skills []string, note string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}

	tx, err := myDb.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Lock this user's résumé rows so two uploads at once can't get the same version number.
	if _, err := tx.Exec(`SELECT id FROM resumes WHERE user_id = $1 FOR UPDATE`, userId); err != nil {
		return err
	}
	var version int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(version), 0) + 1 FROM resumes WHERE user_id = $1`, userId).Scan(&version); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE resumes SET is_current = 0 WHERE user_id = $1`, userId); err != nil {
		log.Println("Error updating resumes:", err)
		return err
	}
	query := `INSERT INTO resumes (user_id, version, filename, file_path, content, skills, note, is_current) VALUES ($1, $2, $3, $4, $5, $6, $7, 1)`
	if _, err := tx.Exec(query, userId, version, filename, filePath, content, utils.ToJSON(skills), note); err != nil {
		log.Println("Error inserting resume:", err)
		return err
	}
	return tx.Commit()
}

// ActivateResume makes an older version the current one. Returns false if it doesn't exist.
func (r *ResumeRepository) ActivateResume(userId, id int64) (bool, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return false, err
	}

	var exists int
	myDb.QueryRow(`SELECT COUNT(*) FROM resumes WHERE id = $1 AND user_id = $2`, id, userId).Scan(&exists)
	if exists == 0 {
		return false, nil
	}
	if _, err := myDb.Exec(`UPDATE resumes SET is_current = (id = $1)::int WHERE user_id = $2`, id, userId); err != nil {
		log.Println("Error activating resume:", err)
		return false, err
	}
	return true, nil
}
