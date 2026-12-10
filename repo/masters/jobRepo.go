package repo

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"hireboat/config"
	"hireboat/jobsources"
	"hireboat/models"
	"hireboat/utils"
)

type JobRepositoryInterface interface {
	FetchJobs(models.JobFilter) ([]*models.Job, error)
	FetchJobSources() ([]string, error)
	GetJobByid(int64) (*models.Job, error)
	AddNewJob(job *models.JobRequest, score float64, matched, missing []string, minYears int) (int64, error)
	AddFoundJob(p jobsources.Posting, score float64, matched, missing []string, minYears int, inCountry bool) (bool, error)
	MarkJobFoundBy(runId int64, source, externalId string)
	UpdateJobStatus(id int64, status string) error
	MarkJobTailored(id int64)
	UpdateJobApplyEmail(id int64, email string) error
	UpdateJobCompany(id int64, website, linkedin *string) error
	FetchJobsForRescore() ([]*models.Job, error)
	UpdateJobScore(id int64, score float64, matched, missing []string)
	FetchJobsWithoutCountry() ([]*models.Job, error)
	UpdateJobInCountry(id int64, inCountry bool)
	GetJobContacts(id int64) *models.CompanyContacts
	GetCompanyContacts(excludeJobId int64, company string) (*models.CompanyContacts, error)
	SaveJobContacts(id int64, contacts *models.CompanyContacts) error
	GetJobPrepAndApplication(id int64) (prepId, applicationId *int64)
}

type JobRepository struct {
}

const jobColumns = `j.id, j.source, j.title, j.company, j.location, j.url, j.apply_email, j.posted_at, j.match_score, j.matched_skills, j.missing_skills,
	j.status, j.found_at, j.min_years,
	EXISTS(SELECT 1 FROM tailored_resumes t WHERE t.job_id = j.id), EXISTS(SELECT 1 FROM interview_preps p WHERE p.job_id = j.id)`

func scanJob(sc interface{ Scan(...any) error }) (*models.Job, error) {
	var job models.Job
	var matched, missing string
	err := sc.Scan(&job.Id, &job.Source, &job.Title, &job.Company, &job.Location, &job.URL, &job.ApplyEmail, &job.PostedAt, &job.MatchScore,
		&matched, &missing, &job.Status, &job.FoundAt, &job.MinYears, &job.HasTailored, &job.HasPrep)
	if err != nil {
		return nil, err
	}
	job.MatchedSkills, job.MissingSkills = utils.FromJSONList(matched), utils.FromJSONList(missing)
	return &job, nil
}

// FetchJobs lists jobs for the Jobs page (max 500).
func (r *JobRepository) FetchJobs(f models.JobFilter) ([]*models.Job, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	where := []string{"j.user_id = ?"}
	args := []any{config.LocalUserID}
	switch f.Status {
	case "":
		where = append(where, "j.status <> 'ignored'")
	case "all":
	default:
		where = append(where, "j.status = ?")
		args = append(args, f.Status)
	}
	if f.Source != "" {
		where = append(where, "j.source = ?")
		args = append(args, f.Source)
	}
	if f.Query != "" {
		where = append(where, "(j.title LIKE ? OR j.company LIKE ? OR j.location LIKE ?)")
		like := "%" + f.Query + "%"
		args = append(args, like, like, like)
	}
	if f.MinScore > 0 {
		where = append(where, "j.match_score >= ?")
		args = append(args, f.MinScore)
	}
	if f.OnlyCountry {
		where = append(where, "(j.in_country <> 0 OR j.status = 'applied')") // always keep jobs you applied to
	}
	if f.RunId > 0 {
		where = append(where, "j.last_run_id = ?")
		args = append(args, f.RunId)
	}
	if f.HasEmail {
		where = append(where, "j.apply_email <> ''")
	}
	order := "j.match_score DESC, j.found_at DESC"
	if f.SortByDate {
		order = "j.found_at DESC, j.match_score DESC"
	}

	query := `SELECT ` + jobColumns + ` FROM jobs j WHERE ` + strings.Join(where, " AND ") + ` ORDER BY ` + order + ` LIMIT 500`
	rows, err := myDb.Query(query, args...)
	if err != nil {
		log.Println("Error fetching jobs:", err)
		return nil, err
	}
	defer rows.Close()

	jobs := []*models.Job{}
	for rows.Next() {
		if job, err := scanJob(rows); err == nil {
			jobs = append(jobs, job)
		}
	}
	return jobs, nil
}

func (r *JobRepository) FetchJobSources() ([]string, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	rows, err := myDb.Query(`SELECT DISTINCT source FROM jobs WHERE user_id = ? ORDER BY source`, config.LocalUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sources := []string{}
	for rows.Next() {
		var s string
		rows.Scan(&s)
		sources = append(sources, s)
	}
	return sources, nil
}

// GetJobByid returns one job including its full description.
func (r *JobRepository) GetJobByid(id int64) (*models.Job, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	job, err := scanJob(myDb.QueryRow(`SELECT `+jobColumns+` FROM jobs j WHERE j.id = ? AND j.user_id = ?`, id, config.LocalUserID))
	if err != nil {
		return nil, err
	}
	myDb.QueryRow(`SELECT description FROM jobs WHERE id = ?`, id).Scan(&job.Description)
	return job, nil
}

// AddNewJob saves a job you found yourself.
func (r *JobRepository) AddNewJob(job *models.JobRequest, score float64, matched, missing []string, minYears int) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}

	query := `INSERT INTO jobs (user_id, source, external_id, title, company, location, description, url, apply_email, posted_at,
		match_score, matched_skills, missing_skills, min_years, in_country)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1)`
	res, err := myDb.Exec(query, config.LocalUserID, job.Source, fmt.Sprintf("manual-%d", time.Now().UnixNano()), job.Title, job.Company,
		job.Location, job.Description, job.URL, job.ApplyEmail, utils.Today(), score, utils.ToJSON(matched), utils.ToJSON(missing), minYears)
	if err != nil {
		log.Println("Error inserting job:", err)
		return 0, err
	}
	return res.LastInsertId()
}

// AddFoundJob saves a job from a search. Returns true if it is new (not saved before).
func (r *JobRepository) AddFoundJob(p jobsources.Posting, score float64, matched, missing []string, minYears int, inCountry bool) (bool, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return false, err
	}

	query := `INSERT OR IGNORE INTO jobs (user_id, source, external_id, title, company, location, description, url, apply_email, posted_at,
		match_score, matched_skills, missing_skills, min_years, in_country, company_website, company_linkedin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := myDb.Exec(query, config.LocalUserID, p.Source, p.ExternalID, p.Title, p.Company, p.Location, p.Description, p.URL,
		p.ApplyEmail, p.PostedAt, score, utils.ToJSON(matched), utils.ToJSON(missing), minYears, utils.BoolToInt(inCountry), p.CompanyWebsite, p.CompanyLinkedIn)
	if err != nil {
		log.Println("Error inserting found job:", err)
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// MarkJobFoundBy remembers which search found the job (the Jobs page can show "results of this search").
func (r *JobRepository) MarkJobFoundBy(runId int64, source, externalId string) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET last_run_id = ? WHERE user_id = ? AND source = ? AND external_id = ?`, runId, config.LocalUserID, source, externalId)
}

func (r *JobRepository) UpdateJobStatus(id int64, status string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`UPDATE jobs SET status = ? WHERE id = ? AND user_id = ?`, status, id, config.LocalUserID)
	return err
}

// MarkJobTailored: "new" → "tailored" once its résumé is made.
func (r *JobRepository) MarkJobTailored(id int64) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET status = 'tailored' WHERE id = ? AND status = 'new'`, id)
}

func (r *JobRepository) UpdateJobApplyEmail(id int64, email string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`UPDATE jobs SET apply_email = ? WHERE id = ? AND user_id = ?`, email, id, config.LocalUserID)
	return err
}

// UpdateJobCompany changes the company website and/or LinkedIn page (nil = leave unchanged).
func (r *JobRepository) UpdateJobCompany(id int64, website, linkedin *string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	if website != nil {
		if _, err := myDb.Exec(`UPDATE jobs SET company_website = ? WHERE id = ? AND user_id = ?`, *website, id, config.LocalUserID); err != nil {
			return err
		}
	}
	if linkedin != nil {
		if _, err := myDb.Exec(`UPDATE jobs SET company_linkedin = ? WHERE id = ? AND user_id = ?`, *linkedin, id, config.LocalUserID); err != nil {
			return err
		}
	}
	return nil
}

// FetchJobsForRescore returns id, title and description of every job (to re-score after a résumé change).
func (r *JobRepository) FetchJobsForRescore() ([]*models.Job, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	rows, err := myDb.Query(`SELECT id, title, description FROM jobs WHERE user_id = ?`, config.LocalUserID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []*models.Job{}
	for rows.Next() {
		var job models.Job
		rows.Scan(&job.Id, &job.Title, &job.Description)
		jobs = append(jobs, &job)
	}
	return jobs, nil
}

func (r *JobRepository) UpdateJobScore(id int64, score float64, matched, missing []string) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET match_score = ?, matched_skills = ?, missing_skills = ? WHERE id = ?`, score, utils.ToJSON(matched), utils.ToJSON(missing), id)
}

// FetchJobsWithoutCountry returns jobs saved before the "in your country" check existed.
func (r *JobRepository) FetchJobsWithoutCountry() ([]*models.Job, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	rows, err := myDb.Query(`SELECT id, location, source FROM jobs WHERE in_country = -1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []*models.Job{}
	for rows.Next() {
		var job models.Job
		rows.Scan(&job.Id, &job.Location, &job.Source)
		jobs = append(jobs, &job)
	}
	return jobs, nil
}

func (r *JobRepository) UpdateJobInCountry(id int64, inCountry bool) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET in_country = ? WHERE id = ?`, utils.BoolToInt(inCountry), id)
}

func parseContactEmails(s string) []models.ContactEmail {
	var out []models.ContactEmail
	_ = json.Unmarshal([]byte(s), &out)
	if out == nil {
		out = []models.ContactEmail{}
	}
	return out
}

// GetJobContacts returns the saved company website, LinkedIn page and emails of a job.
func (r *JobRepository) GetJobContacts(id int64) *models.CompanyContacts {
	contacts := &models.CompanyContacts{Emails: []models.ContactEmail{}, Notes: []string{}}
	myDb, err := config.DbConnection()
	if err != nil {
		return contacts
	}
	var emails string
	myDb.QueryRow(`SELECT company_website, company_linkedin, contact_emails, contacts_checked FROM jobs WHERE id = ? AND user_id = ?`, id, config.LocalUserID).
		Scan(&contacts.Website, &contacts.LinkedIn, &emails, &contacts.Checked)
	contacts.Emails = parseContactEmails(emails)
	return contacts
}

// GetCompanyContacts returns contacts already found for another job of the same company.
func (r *JobRepository) GetCompanyContacts(excludeJobId int64, company string) (*models.CompanyContacts, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	var contacts models.CompanyContacts
	var emails string
	query := `SELECT company_website, company_linkedin, contact_emails FROM jobs
		WHERE user_id = ? AND id <> ? AND contacts_checked = 1 AND lower(trim(company)) = lower(trim(?)) AND company_website <> ''
		ORDER BY id DESC LIMIT 1`
	err = myDb.QueryRow(query, config.LocalUserID, excludeJobId, company).Scan(&contacts.Website, &contacts.LinkedIn, &emails)
	if err != nil {
		return nil, err
	}
	contacts.Emails = parseContactEmails(emails)
	return &contacts, nil
}

func (r *JobRepository) SaveJobContacts(id int64, contacts *models.CompanyContacts) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	query := `UPDATE jobs SET company_website = ?, company_linkedin = ?, contact_emails = ?, contacts_checked = 1 WHERE id = ?`
	_, err = myDb.Exec(query, contacts.Website, contacts.LinkedIn, utils.ToJSON(contacts.Emails), id)
	if err != nil {
		log.Println("Error saving contacts:", err)
	}
	return err
}

// GetJobPrepAndApplication returns the interview prep and application of a job (nil when there is none).
func (r *JobRepository) GetJobPrepAndApplication(id int64) (prepId, applicationId *int64) {
	myDb, err := config.DbConnection()
	if err != nil {
		return nil, nil
	}
	var prep, app sql.NullInt64
	myDb.QueryRow(`SELECT id FROM interview_preps WHERE job_id = ? AND user_id = ?`, id, config.LocalUserID).Scan(&prep)
	myDb.QueryRow(`SELECT id FROM applications WHERE job_id = ? AND user_id = ?`, id, config.LocalUserID).Scan(&app)
	if prep.Valid {
		prepId = &prep.Int64
	}
	if app.Valid {
		applicationId = &app.Int64
	}
	return prepId, applicationId
}
