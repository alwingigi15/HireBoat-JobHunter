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
	FetchJobs(userId int64, f models.JobFilter) ([]*models.Job, error)
	FetchJobSources(userId int64) ([]string, error)
	GetJobByid(userId, id int64) (*models.Job, error)
	AddNewJob(userId int64, job *models.JobRequest, score float64, matched, missing []string, minYears int) (int64, error)
	AddFoundJob(userId int64, p jobsources.Posting, score float64, matched, missing []string, minYears int, inCountry bool) (bool, error)
	MarkJobFoundBy(userId, runId int64, source, externalId string)
	UpdateJobStatus(userId, id int64, status string) error
	MarkJobTailored(userId, id int64)
	UpdateJobApplyEmail(userId, id int64, email string) error
	UpdateJobCompany(userId, id int64, website, linkedin *string) error
	FetchJobsForRescore(userId int64) ([]*models.Job, error)
	UpdateJobScore(userId, id int64, score float64, matched, missing []string)
	FetchJobsWithoutCountry() ([]*models.Job, error)
	UpdateJobInCountry(id int64, inCountry bool)
	GetJobContacts(userId, id int64) *models.CompanyContacts
	GetCompanyContacts(userId, excludeJobId int64, company string) (*models.CompanyContacts, error)
	SaveJobContacts(userId, id int64, contacts *models.CompanyContacts) error
	GetJobPrepAndApplication(userId, id int64) (prepId, applicationId *int64)
}

type JobRepository struct {
}

const jobColumns = `j.id, j.source, j.title, j.company, j.location, j.url, j.apply_email, j.posted_at, j.match_score, j.matched_skills, j.missing_skills,
	j.status, to_char(j.found_at, 'YYYY-MM-DD HH24:MI:SS'), j.min_years,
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
func (r *JobRepository) FetchJobs(userId int64, f models.JobFilter) ([]*models.Job, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	args := []any{userId}
	where := []string{"j.user_id = $1"}
	// arg adds a query argument and returns its placeholder ($2, $3, …)
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	switch f.Status {
	case "":
		where = append(where, "j.status <> 'ignored'")
	case "all":
	default:
		where = append(where, "j.status = "+arg(f.Status))
	}
	if f.Source != "" {
		where = append(where, "j.source = "+arg(f.Source))
	}
	if f.Query != "" {
		like := arg("%" + f.Query + "%")
		where = append(where, "(j.title ILIKE "+like+" OR j.company ILIKE "+like+" OR j.location ILIKE "+like+")")
	}
	if f.MinScore > 0 {
		where = append(where, "j.match_score >= "+arg(f.MinScore))
	}
	if f.OnlyCountry {
		where = append(where, "(j.in_country <> 0 OR j.status = 'applied')") // always keep jobs you applied to
	}
	if f.RunId > 0 {
		where = append(where, "j.last_run_id = "+arg(f.RunId))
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
		job, err := scanJob(rows)
		if err != nil {
			log.Println("Error scanning job:", err)
			continue
		}
		jobs = append(jobs, job)
	}
	return jobs, rows.Err()
}

func (r *JobRepository) FetchJobSources(userId int64) ([]string, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	rows, err := myDb.Query(`SELECT DISTINCT source FROM jobs WHERE user_id = $1 ORDER BY source`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	sources := []string{}
	for rows.Next() {
		var s string
		if rows.Scan(&s) == nil {
			sources = append(sources, s)
		}
	}
	return sources, rows.Err()
}

// GetJobByid returns one job including its full description.
func (r *JobRepository) GetJobByid(userId, id int64) (*models.Job, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	job, err := scanJob(myDb.QueryRow(`SELECT `+jobColumns+` FROM jobs j WHERE j.id = $1 AND j.user_id = $2`, id, userId))
	if err != nil {
		return nil, err
	}
	myDb.QueryRow(`SELECT description FROM jobs WHERE id = $1 AND user_id = $2`, id, userId).Scan(&job.Description)
	return job, nil
}

// AddNewJob saves a job you found yourself.
func (r *JobRepository) AddNewJob(userId int64, job *models.JobRequest, score float64, matched, missing []string, minYears int) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return 0, err
	}

	query := `INSERT INTO jobs (user_id, source, external_id, title, company, location, description, url, apply_email, posted_at,
		match_score, matched_skills, missing_skills, min_years, in_country)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, 1) RETURNING id`
	var id int64
	err = myDb.QueryRow(query, userId, job.Source, fmt.Sprintf("manual-%d", time.Now().UnixNano()), job.Title, job.Company,
		job.Location, job.Description, job.URL, job.ApplyEmail, utils.Today(), score, utils.ToJSON(matched), utils.ToJSON(missing), minYears).Scan(&id)
	if err != nil {
		log.Println("Error inserting job:", err)
		return 0, err
	}
	return id, nil
}

// AddFoundJob saves a job from a search. Returns true if it is new (not saved before).
func (r *JobRepository) AddFoundJob(userId int64, p jobsources.Posting, score float64, matched, missing []string, minYears int, inCountry bool) (bool, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return false, err
	}

	query := `INSERT INTO jobs (user_id, source, external_id, title, company, location, description, url, apply_email, posted_at,
		match_score, matched_skills, missing_skills, min_years, in_country, company_website, company_linkedin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		ON CONFLICT (user_id, source, external_id) DO NOTHING`
	res, err := myDb.Exec(query, userId, p.Source, p.ExternalID, p.Title, p.Company, p.Location, p.Description, p.URL,
		p.ApplyEmail, p.PostedAt, score, utils.ToJSON(matched), utils.ToJSON(missing), minYears, utils.BoolToInt(inCountry), p.CompanyWebsite, p.CompanyLinkedIn)
	if err != nil {
		log.Println("Error inserting found job:", err)
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// MarkJobFoundBy remembers which search found the job (the Jobs page can show "results of this search").
func (r *JobRepository) MarkJobFoundBy(userId, runId int64, source, externalId string) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET last_run_id = $1 WHERE user_id = $2 AND source = $3 AND external_id = $4`, runId, userId, source, externalId)
}

func (r *JobRepository) UpdateJobStatus(userId, id int64, status string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`UPDATE jobs SET status = $1 WHERE id = $2 AND user_id = $3`, status, id, userId)
	return err
}

// MarkJobTailored: "new" → "tailored" once its résumé is made.
func (r *JobRepository) MarkJobTailored(userId, id int64) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET status = 'tailored' WHERE id = $1 AND user_id = $2 AND status = 'new'`, id, userId)
}

func (r *JobRepository) UpdateJobApplyEmail(userId, id int64, email string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`UPDATE jobs SET apply_email = $1 WHERE id = $2 AND user_id = $3`, email, id, userId)
	return err
}

// UpdateJobCompany changes the company website and/or LinkedIn page (nil = leave unchanged).
func (r *JobRepository) UpdateJobCompany(userId, id int64, website, linkedin *string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	if website != nil {
		if _, err := myDb.Exec(`UPDATE jobs SET company_website = $1 WHERE id = $2 AND user_id = $3`, *website, id, userId); err != nil {
			return err
		}
	}
	if linkedin != nil {
		if _, err := myDb.Exec(`UPDATE jobs SET company_linkedin = $1 WHERE id = $2 AND user_id = $3`, *linkedin, id, userId); err != nil {
			return err
		}
	}
	return nil
}

// FetchJobsForRescore returns id, title and description of every job (to re-score after a résumé change).
func (r *JobRepository) FetchJobsForRescore(userId int64) ([]*models.Job, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	rows, err := myDb.Query(`SELECT id, title, description FROM jobs WHERE user_id = $1`, userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	jobs := []*models.Job{}
	for rows.Next() {
		var job models.Job
		if rows.Scan(&job.Id, &job.Title, &job.Description) == nil {
			jobs = append(jobs, &job)
		}
	}
	return jobs, rows.Err()
}

func (r *JobRepository) UpdateJobScore(userId, id int64, score float64, matched, missing []string) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET match_score = $1, matched_skills = $2, missing_skills = $3 WHERE id = $4 AND user_id = $5`,
		score, utils.ToJSON(matched), utils.ToJSON(missing), id, userId)
}

// FetchJobsWithoutCountry returns jobs (of every user) whose "in your country" flag is not set yet.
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
		if rows.Scan(&job.Id, &job.Location, &job.Source) == nil {
			jobs = append(jobs, &job)
		}
	}
	return jobs, rows.Err()
}

func (r *JobRepository) UpdateJobInCountry(id int64, inCountry bool) {
	myDb, err := config.DbConnection()
	if err != nil {
		return
	}
	myDb.Exec(`UPDATE jobs SET in_country = $1 WHERE id = $2`, utils.BoolToInt(inCountry), id)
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
func (r *JobRepository) GetJobContacts(userId, id int64) *models.CompanyContacts {
	contacts := &models.CompanyContacts{Emails: []models.ContactEmail{}, Notes: []string{}}
	myDb, err := config.DbConnection()
	if err != nil {
		return contacts
	}
	var emails string
	var checked int
	myDb.QueryRow(`SELECT company_website, company_linkedin, contact_emails, contacts_checked FROM jobs WHERE id = $1 AND user_id = $2`, id, userId).
		Scan(&contacts.Website, &contacts.LinkedIn, &emails, &checked)
	contacts.Emails, contacts.Checked = parseContactEmails(emails), checked == 1
	return contacts
}

// GetCompanyContacts returns contacts already found for another job of the same company.
func (r *JobRepository) GetCompanyContacts(userId, excludeJobId int64, company string) (*models.CompanyContacts, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	var contacts models.CompanyContacts
	var emails string
	query := `SELECT company_website, company_linkedin, contact_emails FROM jobs
		WHERE user_id = $1 AND id <> $2 AND contacts_checked = 1 AND lower(trim(company)) = lower(trim($3)) AND company_website <> ''
		ORDER BY id DESC LIMIT 1`
	err = myDb.QueryRow(query, userId, excludeJobId, company).Scan(&contacts.Website, &contacts.LinkedIn, &emails)
	if err != nil {
		return nil, err
	}
	contacts.Emails = parseContactEmails(emails)
	return &contacts, nil
}

func (r *JobRepository) SaveJobContacts(userId, id int64, contacts *models.CompanyContacts) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	query := `UPDATE jobs SET company_website = $1, company_linkedin = $2, contact_emails = $3, contacts_checked = 1 WHERE id = $4 AND user_id = $5`
	_, err = myDb.Exec(query, contacts.Website, contacts.LinkedIn, utils.ToJSON(contacts.Emails), id, userId)
	if err != nil {
		log.Println("Error saving contacts:", err)
	}
	return err
}

// GetJobPrepAndApplication returns the interview prep and application of a job (nil when there is none).
func (r *JobRepository) GetJobPrepAndApplication(userId, id int64) (prepId, applicationId *int64) {
	myDb, err := config.DbConnection()
	if err != nil {
		return nil, nil
	}
	var prep, app sql.NullInt64
	myDb.QueryRow(`SELECT id FROM interview_preps WHERE job_id = $1 AND user_id = $2 ORDER BY id DESC LIMIT 1`, id, userId).Scan(&prep)
	myDb.QueryRow(`SELECT id FROM applications WHERE job_id = $1 AND user_id = $2 ORDER BY id DESC LIMIT 1`, id, userId).Scan(&app)
	if prep.Valid {
		prepId = &prep.Int64
	}
	if app.Valid {
		applicationId = &app.Int64
	}
	return prepId, applicationId
}
