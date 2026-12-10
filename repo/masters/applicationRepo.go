package repo

import (
	"database/sql"
	"log"

	"hireboat/config"
	"hireboat/models"
	"hireboat/utils"
)

type ApplicationRepositoryInterface interface {
	FetchApplications(status string) ([]*models.Application, error)
	FetchAwaitingApplications() ([]*models.FollowupCandidate, error)
	GetApplicationByid(int64) (*models.Application, error)
	GetApplicationIdByJob(jobId int64) (int64, error)
	AddNewApplication(*models.Application) (int64, error)
	UpdateApplication(int64, *models.Application) error
	UpdateApplicationEmailIfEmpty(id int64, email string)
	DeleteApplication(int64) error
	AddFollowup(int64) (bool, error)
}

type ApplicationRepository struct {
}

// FetchApplications lists your Applications Sheet (newest first). status "" = all.
func (r *ApplicationRepository) FetchApplications(status string) ([]*models.Application, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	query := `SELECT id, job_id, company, role, company_email, location, source, job_url, applied_date, method, status, followup_count, last_followup_at, notes,
		CAST(julianday(?) - julianday(applied_date) AS INTEGER) FROM applications WHERE user_id = ?`
	args := []any{utils.Today(), config.LocalUserID}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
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
		rows.Scan(&app.Id, &jobId, &app.Company, &app.Role, &app.CompanyEmail, &app.Location, &app.Source, &app.JobURL, &app.AppliedDate,
			&app.Method, &app.Status, &app.FollowupCount, &lastFollowup, &app.Notes, &app.DaysSince)
		if jobId.Valid {
			app.JobId = &jobId.Int64
		}
		if lastFollowup.Valid {
			app.LastFollowupAt = &lastFollowup.String
		}
		applications = append(applications, &app)
	}
	return applications, nil
}

// FetchAwaitingApplications lists applications still waiting for a reply, with days since you applied.
func (r *ApplicationRepository) FetchAwaitingApplications() ([]*models.FollowupCandidate, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	query := `SELECT id, company, role, company_email, applied_date, followup_count, CAST(julianday(?) - julianday(applied_date) AS INTEGER)
		FROM applications WHERE user_id = ? AND status = 'applied' ORDER BY applied_date`
	rows, err := myDb.Query(query, utils.Today(), config.LocalUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []*models.FollowupCandidate{}
	for rows.Next() {
		var c models.FollowupCandidate
		rows.Scan(&c.ApplicationId, &c.Company, &c.Role, &c.CompanyEmail, &c.AppliedDate, &c.FollowupCount, &c.DaysAgo)
		list = append(list, &c)
	}
	return list, nil
}

func (r *ApplicationRepository) GetApplicationByid(id int64) (*models.Application, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	var app models.Application
	query := `SELECT id, company, role, company_email, applied_date, followup_count FROM applications WHERE id = ? AND user_id = ?`
	err = myDb.QueryRow(query, id, config.LocalUserID).Scan(&app.Id, &app.Company, &app.Role, &app.CompanyEmail, &app.AppliedDate, &app.FollowupCount)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *ApplicationRepository) GetApplicationIdByJob(jobId int64) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return 0, err
	}
	var id int64
	err = myDb.QueryRow(`SELECT id FROM applications WHERE user_id = ? AND job_id = ?`, config.LocalUserID, jobId).Scan(&id)
	return id, err
}

func (r *ApplicationRepository) AddNewApplication(app *models.Application) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}

	query := `INSERT INTO applications (user_id, job_id, company, role, company_email, location, source, job_url, applied_date, method, status, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := myDb.Exec(query, config.LocalUserID, app.JobId, app.Company, app.Role, app.CompanyEmail, app.Location, app.Source, app.JobURL,
		app.AppliedDate, app.Method, app.Status, app.Notes)
	if err != nil {
		log.Println("Error inserting application:", err)
		return 0, err
	}
	return res.LastInsertId()
}

func (r *ApplicationRepository) UpdateApplication(id int64, app *models.Application) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}

	query := `UPDATE applications SET company = ?, role = ?, company_email = ?, location = ?, source = ?, job_url = ?, applied_date = ?, method = ?,
		status = ?, notes = ? WHERE id = ? AND user_id = ?`
	_, err = myDb.Exec(query, app.Company, app.Role, app.CompanyEmail, app.Location, app.Source, app.JobURL, app.AppliedDate, app.Method,
		app.Status, app.Notes, id, config.LocalUserID)
	if err != nil {
		log.Println("Error updating application:", err)
	}
	return err
}

func (r *ApplicationRepository) UpdateApplicationEmailIfEmpty(id int64, email string) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE applications SET company_email = ? WHERE id = ? AND company_email = ''`, email, id)
}

func (r *ApplicationRepository) DeleteApplication(id int64) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`DELETE FROM applications WHERE id = ? AND user_id = ?`, id, config.LocalUserID)
	return err
}

// AddFollowup counts one more follow-up email sent today. Returns false if the application doesn't exist.
func (r *ApplicationRepository) AddFollowup(id int64) (bool, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return false, err
	}
	res, err := myDb.Exec(`UPDATE applications SET followup_count = followup_count + 1, last_followup_at = ? WHERE id = ? AND user_id = ?`,
		utils.Today(), id, config.LocalUserID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
