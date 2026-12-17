package repo

import (
	"database/sql"
	"fmt"
	"log"

	"hireboat/config"
	"hireboat/models"
	"hireboat/utils"
)

type ApplicationRepositoryInterface interface {
	FetchApplications(userId int64, status string) ([]*models.Application, error)
	FetchAwaitingApplications(userId int64) ([]*models.FollowupCandidate, error)
	GetApplicationByid(userId, id int64) (*models.Application, error)
	GetApplicationIdByJob(userId, jobId int64) (int64, error)
	AddNewApplication(userId int64, app *models.Application) (int64, error)
	UpdateApplication(userId, id int64, app *models.Application) error
	UpdateApplicationEmailIfEmpty(userId, id int64, email string)
	DeleteApplication(userId, id int64) error
	AddFollowup(userId, id int64) (bool, error)
}

type ApplicationRepository struct {
}

// FetchApplications lists your Applications Sheet (newest first). status "" = all.
func (r *ApplicationRepository) FetchApplications(userId int64, status string) ([]*models.Application, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	query := `SELECT id, job_id, company, role, company_email, location, source, job_url, applied_date, method, status, followup_count, last_followup_at, notes,
		($1::date - applied_date::date) FROM applications WHERE user_id = $2`
	args := []any{utils.Today(), userId}
	if status != "" {
		args = append(args, status)
		query += fmt.Sprintf(" AND status = $%d", len(args))
	}
	rows, err := myDb.Query(query+" ORDER BY applied_date DESC, id DESC", args...)
	if err != nil {
		log.Println("Error fetching applications:", err)
		return nil, err
	}
	defer rows.Close()

	applications := []*models.Application{}
	for rows.Next() {
		var app models.Application
		var jobId sql.NullInt64
		var lastFollowup sql.NullString
		if err := rows.Scan(&app.Id, &jobId, &app.Company, &app.Role, &app.CompanyEmail, &app.Location, &app.Source, &app.JobURL, &app.AppliedDate,
			&app.Method, &app.Status, &app.FollowupCount, &lastFollowup, &app.Notes, &app.DaysSince); err != nil {
			log.Println("Error scanning application:", err)
			continue
		}
		if jobId.Valid {
			app.JobId = &jobId.Int64
		}
		if lastFollowup.Valid {
			app.LastFollowupAt = &lastFollowup.String
		}
		applications = append(applications, &app)
	}
	return applications, rows.Err()
}

// FetchAwaitingApplications lists applications still waiting for a reply, with days since you applied.
func (r *ApplicationRepository) FetchAwaitingApplications(userId int64) ([]*models.FollowupCandidate, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	query := `SELECT id, company, role, company_email, applied_date, followup_count, ($1::date - applied_date::date)
		FROM applications WHERE user_id = $2 AND status = 'applied' ORDER BY applied_date`
	rows, err := myDb.Query(query, utils.Today(), userId)
	if err != nil {
		log.Println("Error fetching awaiting applications:", err)
		return nil, err
	}
	defer rows.Close()

	list := []*models.FollowupCandidate{}
	for rows.Next() {
		var c models.FollowupCandidate
		if err := rows.Scan(&c.ApplicationId, &c.Company, &c.Role, &c.CompanyEmail, &c.AppliedDate, &c.FollowupCount, &c.DaysAgo); err != nil {
			continue
		}
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *ApplicationRepository) GetApplicationByid(userId, id int64) (*models.Application, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	var app models.Application
	query := `SELECT id, company, role, company_email, applied_date, followup_count FROM applications WHERE id = $1 AND user_id = $2`
	err = myDb.QueryRow(query, id, userId).Scan(&app.Id, &app.Company, &app.Role, &app.CompanyEmail, &app.AppliedDate, &app.FollowupCount)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *ApplicationRepository) GetApplicationIdByJob(userId, jobId int64) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return 0, err
	}
	var id int64
	err = myDb.QueryRow(`SELECT id FROM applications WHERE user_id = $1 AND job_id = $2`, userId, jobId).Scan(&id)
	return id, err
}

func (r *ApplicationRepository) AddNewApplication(userId int64, app *models.Application) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}

	query := `INSERT INTO applications (user_id, job_id, company, role, company_email, location, source, job_url, applied_date, method, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id`
	var id int64
	err = myDb.QueryRow(query, userId, app.JobId, app.Company, app.Role, app.CompanyEmail, app.Location, app.Source, app.JobURL,
		app.AppliedDate, app.Method, app.Status, app.Notes).Scan(&id)
	if err != nil {
		log.Println("Error inserting application:", err)
		return 0, err
	}
	return id, nil
}

func (r *ApplicationRepository) UpdateApplication(userId, id int64, app *models.Application) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}

	query := `UPDATE applications SET company = $1, role = $2, company_email = $3, location = $4, source = $5, job_url = $6, applied_date = $7, method = $8,
		status = $9, notes = $10 WHERE id = $11 AND user_id = $12`
	_, err = myDb.Exec(query, app.Company, app.Role, app.CompanyEmail, app.Location, app.Source, app.JobURL, app.AppliedDate, app.Method,
		app.Status, app.Notes, id, userId)
	if err != nil {
		log.Println("Error updating application:", err)
	}
	return err
}

func (r *ApplicationRepository) UpdateApplicationEmailIfEmpty(userId, id int64, email string) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE applications SET company_email = $1 WHERE id = $2 AND user_id = $3 AND company_email = ''`, email, id, userId)
}

func (r *ApplicationRepository) DeleteApplication(userId, id int64) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`DELETE FROM applications WHERE id = $1 AND user_id = $2`, id, userId)
	return err
}

// AddFollowup counts one more follow-up email sent today. Returns false if the application doesn't exist.
func (r *ApplicationRepository) AddFollowup(userId, id int64) (bool, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return false, err
	}
	res, err := myDb.Exec(`UPDATE applications SET followup_count = followup_count + 1, last_followup_at = $1 WHERE id = $2 AND user_id = $3`,
		utils.Today(), id, userId)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
