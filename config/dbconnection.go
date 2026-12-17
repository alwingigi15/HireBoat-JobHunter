package config

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // PostgreSQL driver ("pgx")
)

var (
	dbOnce sync.Once
	myDb   *sql.DB
	dbErr  error
)

// DbConnection returns the PostgreSQL connection pool (opened once, then shared by every repository).
// Don't Close() it in a repository.
func DbConnection() (*sql.DB, error) {
	dbOnce.Do(func() {
		cfg, err := LoadConfig()
		if err != nil {
			dbErr = err
			return
		}
		dsn := (&url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(cfg.DBUser, cfg.DBPassword),
			Host:     cfg.DBHost + ":" + cfg.DBPort,
			Path:     cfg.DBName,
			RawQuery: url.Values{"sslmode": {cfg.SSLMode}}.Encode(),
		}).String()

		fmt.Printf("postgres connection establishing ... %s@%s:%s/%s\n", cfg.DBUser, cfg.DBHost, cfg.DBPort, cfg.DBName)
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			dbErr = err
			return
		}
		db.SetMaxOpenConns(20)
		db.SetMaxIdleConns(5)
		db.SetConnMaxIdleTime(5 * time.Minute)
		if err := db.Ping(); err != nil {
			db.Close()
			dbErr = err
			return
		}
		myDb = db
		if err := MigrateTables(); err != nil {
			dbErr = err
			return
		}
		fmt.Println("postgres connected successfully")
	})
	return myDb, dbErr
}

// CloseDb closes the shared database when the server stops.
func CloseDb() {
	if myDb != nil {
		myDb.Close()
	}
}

// nowUTC is the default for every timestamp column (all timestamps are stored in UTC).
const nowUTC = `(now() AT TIME ZONE 'utc')`

// MigrateTables creates the tables and indexes (if missing).
func MigrateTables() error {
	db := myDb
	if db == nil {
		return fmt.Errorf("database is not open")
	}

	steps := []struct{ name, query string }{
		// users (accounts: register with name, email and password)
		{"users", `
	CREATE TABLE IF NOT EXISTS users (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	email TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `
);`},

		// user_sessions (one row per logged-in browser; only a SHA-256 of the cookie token is stored)
		{"user_sessions", `
	CREATE TABLE IF NOT EXISTS user_sessions (
	token_hash TEXT PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `,
	expires_at TIMESTAMP NOT NULL
);`},

		// user_settings (profile, what to search, follow-up timing)
		{"user_settings", `
	CREATE TABLE IF NOT EXISTS user_settings (
	user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	full_name TEXT NOT NULL DEFAULT '',
	email TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL DEFAULT '',
	linkedin_url TEXT NOT NULL DEFAULT '',
	job_titles TEXT NOT NULL DEFAULT '',
	locations TEXT NOT NULL DEFAULT '',
	experience_years INTEGER NOT NULL DEFAULT 0,
	auto_search INTEGER NOT NULL DEFAULT 1,
	hide_senior INTEGER NOT NULL DEFAULT 1,
	only_country INTEGER NOT NULL DEFAULT 1,
	followup_days_1 INTEGER NOT NULL DEFAULT 7,
	followup_days_2 INTEGER NOT NULL DEFAULT 14,
	signature TEXT NOT NULL DEFAULT ''
);`},

		// resumes (every version of your master résumé)
		{"resumes", `
	CREATE TABLE IF NOT EXISTS resumes (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	version INTEGER NOT NULL,
	filename TEXT NOT NULL,
	file_path TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL,
	skills TEXT NOT NULL DEFAULT '[]',
	note TEXT NOT NULL DEFAULT '',
	is_current INTEGER NOT NULL DEFAULT 1,
	created_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `
);`},

		// jobs (found by searches or added by you)
		{"jobs", `
	CREATE TABLE IF NOT EXISTS jobs (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	source TEXT NOT NULL,
	external_id TEXT NOT NULL,
	title TEXT NOT NULL,
	company TEXT NOT NULL,
	location TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	url TEXT NOT NULL DEFAULT '',
	apply_email TEXT NOT NULL DEFAULT '',
	posted_at TEXT NOT NULL DEFAULT '',
	match_score DOUBLE PRECISION NOT NULL DEFAULT 0,
	matched_skills TEXT NOT NULL DEFAULT '[]',
	missing_skills TEXT NOT NULL DEFAULT '[]',
	status TEXT NOT NULL DEFAULT 'new',
	min_years INTEGER NOT NULL DEFAULT 0,
	in_country INTEGER NOT NULL DEFAULT -1,
	company_website TEXT NOT NULL DEFAULT '',
	company_linkedin TEXT NOT NULL DEFAULT '',
	contact_emails TEXT NOT NULL DEFAULT '[]',
	contacts_checked INTEGER NOT NULL DEFAULT 0,
	last_run_id BIGINT NOT NULL DEFAULT 0,
	found_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `,
	UNIQUE(user_id, source, external_id)
);`},

		// tailored_resumes (the résumé made for one job)
		{"tailored_resumes", `
	CREATE TABLE IF NOT EXISTS tailored_resumes (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	job_id BIGINT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	base_resume_id BIGINT NOT NULL,
	content TEXT NOT NULL,
	changes TEXT NOT NULL DEFAULT '',
	pdf_path TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `
);`},

		// applications (your Applications Sheet)
		{"applications", `
	CREATE TABLE IF NOT EXISTS applications (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	job_id BIGINT REFERENCES jobs(id) ON DELETE SET NULL,
	company TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT '',
	company_email TEXT NOT NULL DEFAULT '',
	location TEXT NOT NULL DEFAULT '',
	source TEXT NOT NULL DEFAULT '',
	job_url TEXT NOT NULL DEFAULT '',
	applied_date TEXT NOT NULL,
	method TEXT NOT NULL DEFAULT 'email',
	status TEXT NOT NULL DEFAULT 'applied',
	followup_count INTEGER NOT NULL DEFAULT 0,
	last_followup_at TEXT,
	notes TEXT NOT NULL DEFAULT '',
	created_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `
);`},

		// interview_preps (questions & answers for one job)
		{"interview_preps", `
	CREATE TABLE IF NOT EXISTS interview_preps (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	job_id BIGINT REFERENCES jobs(id) ON DELETE CASCADE,
	company TEXT NOT NULL,
	role TEXT NOT NULL,
	content TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `
);`},

		// search_runs (history of searches)
		{"search_runs", `
	CREATE TABLE IF NOT EXISTS search_runs (
	id BIGSERIAL PRIMARY KEY,
	user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	trigger TEXT NOT NULL,
	started_at TIMESTAMP NOT NULL DEFAULT ` + nowUTC + `,
	finished_at TIMESTAMP,
	found INTEGER NOT NULL DEFAULT 0,
	matched INTEGER NOT NULL DEFAULT 0,
	new_jobs INTEGER NOT NULL DEFAULT 0,
	errors TEXT NOT NULL DEFAULT ''
);`},

		{"indexes", `
	CREATE INDEX IF NOT EXISTS idx_sessions_user ON user_sessions(user_id);
	CREATE INDEX IF NOT EXISTS idx_jobs_user ON jobs(user_id, found_at);
	CREATE INDEX IF NOT EXISTS idx_apps_user ON applications(user_id, applied_date);
	CREATE INDEX IF NOT EXISTS idx_resumes_user ON resumes(user_id);
	CREATE INDEX IF NOT EXISTS idx_tailored_job ON tailored_resumes(job_id);
	CREATE INDEX IF NOT EXISTS idx_preps_job ON interview_preps(job_id);
	CREATE INDEX IF NOT EXISTS idx_runs_user ON search_runs(user_id);`},
	}
	for _, st := range steps {
		if _, err := db.Exec(st.query); err != nil {
			return fmt.Errorf("error creating %s: %v", st.name, err)
		}
	}

	// Remove expired logins.
	db.Exec(`DELETE FROM user_sessions WHERE expires_at < ` + nowUTC)

	log.Println("tables ready")
	return nil
}
