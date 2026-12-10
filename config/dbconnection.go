package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	_ "modernc.org/sqlite"
)

var (
	dbOnce sync.Once
	myDb   *sql.DB
	dbErr  error
)

// DbConnection returns the SQLite database (opened once, then shared by every repository).
// Don't Close() it in a repository: SQLite works best with one shared connection.
func DbConnection() (*sql.DB, error) {
	dbOnce.Do(func() {
		cfg, err := LoadConfig()
		if err != nil {
			dbErr = err
			return
		}
		if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
			dbErr = err
			return
		}
		fmt.Println("sqlite connection establishing ...", cfg.DBPath)
		db, err := sql.Open("sqlite", "file:"+cfg.DBPath+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
		if err != nil {
			dbErr = err
			return
		}
		db.SetMaxOpenConns(1) // SQLite: serialize access
		if err := db.Ping(); err != nil {
			dbErr = err
			return
		}
		myDb = db
		if err := MigrateTables(); err != nil {
			dbErr = err
			return
		}
		fmt.Println("sqlite connected successfully")
	})
	return myDb, dbErr
}

// CloseDb closes the shared database when the server stops.
func CloseDb() {
	if myDb != nil {
		myDb.Close()
	}
}

// MigrateTables creates the tables (if missing) and adds columns introduced after the first release.
func MigrateTables() error {
	db := myDb
	if db == nil {
		return fmt.Errorf("database is not open")
	}

	// users (single local user)
	createUsersQuery := `
	CREATE TABLE IF NOT EXISTS users (
	id INTEGER PRIMARY KEY,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(createUsersQuery); err != nil {
		return fmt.Errorf("error creating users table: %v", err)
	}

	// user_settings (profile, what to search, follow-up timing)
	createSettingsQuery := `
	CREATE TABLE IF NOT EXISTS user_settings (
	user_id INTEGER PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
	full_name TEXT NOT NULL DEFAULT '',
	email TEXT NOT NULL DEFAULT '',
	phone TEXT NOT NULL DEFAULT '',
	linkedin_url TEXT NOT NULL DEFAULT '',
	job_titles TEXT NOT NULL DEFAULT '',
	locations TEXT NOT NULL DEFAULT '',
	experience_years INTEGER NOT NULL DEFAULT 0,
	auto_search INTEGER NOT NULL DEFAULT 1,
	followup_days_1 INTEGER NOT NULL DEFAULT 7,
	followup_days_2 INTEGER NOT NULL DEFAULT 14,
	signature TEXT NOT NULL DEFAULT ''
);`
	if _, err := db.Exec(createSettingsQuery); err != nil {
		return fmt.Errorf("error creating user_settings table: %v", err)
	}

	// resumes (every version of your master résumé)
	createResumesQuery := `
	CREATE TABLE IF NOT EXISTS resumes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	version INTEGER NOT NULL,
	filename TEXT NOT NULL,
	file_path TEXT NOT NULL DEFAULT '',
	content TEXT NOT NULL,
	skills TEXT NOT NULL DEFAULT '[]',
	note TEXT NOT NULL DEFAULT '',
	is_current INTEGER NOT NULL DEFAULT 1,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(createResumesQuery); err != nil {
		return fmt.Errorf("error creating resumes table: %v", err)
	}

	// jobs (found by searches or added by you)
	createJobsQuery := `
	CREATE TABLE IF NOT EXISTS jobs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	source TEXT NOT NULL,
	external_id TEXT NOT NULL,
	title TEXT NOT NULL,
	company TEXT NOT NULL,
	location TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	url TEXT NOT NULL DEFAULT '',
	apply_email TEXT NOT NULL DEFAULT '',
	posted_at TEXT NOT NULL DEFAULT '',
	match_score REAL NOT NULL DEFAULT 0,
	matched_skills TEXT NOT NULL DEFAULT '[]',
	missing_skills TEXT NOT NULL DEFAULT '[]',
	status TEXT NOT NULL DEFAULT 'new',
	found_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(user_id, source, external_id)
);`
	if _, err := db.Exec(createJobsQuery); err != nil {
		return fmt.Errorf("error creating jobs table: %v", err)
	}

	// tailored_resumes (the résumé made for one job)
	createTailoredQuery := `
	CREATE TABLE IF NOT EXISTS tailored_resumes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	job_id INTEGER NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
	base_resume_id INTEGER NOT NULL,
	content TEXT NOT NULL,
	changes TEXT NOT NULL DEFAULT '',
	pdf_path TEXT NOT NULL DEFAULT '',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(createTailoredQuery); err != nil {
		return fmt.Errorf("error creating tailored_resumes table: %v", err)
	}

	// applications (your Applications Sheet)
	createApplicationsQuery := `
	CREATE TABLE IF NOT EXISTS applications (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	job_id INTEGER REFERENCES jobs(id) ON DELETE SET NULL,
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
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(createApplicationsQuery); err != nil {
		return fmt.Errorf("error creating applications table: %v", err)
	}

	// interview_preps (questions & answers for one job)
	createPrepsQuery := `
	CREATE TABLE IF NOT EXISTS interview_preps (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	job_id INTEGER REFERENCES jobs(id) ON DELETE CASCADE,
	company TEXT NOT NULL,
	role TEXT NOT NULL,
	content TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`
	if _, err := db.Exec(createPrepsQuery); err != nil {
		return fmt.Errorf("error creating interview_preps table: %v", err)
	}

	// search_runs (history of searches)
	createSearchRunsQuery := `
	CREATE TABLE IF NOT EXISTS search_runs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	trigger TEXT NOT NULL,
	started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	finished_at DATETIME,
	found INTEGER NOT NULL DEFAULT 0,
	matched INTEGER NOT NULL DEFAULT 0,
	new_jobs INTEGER NOT NULL DEFAULT 0,
	errors TEXT NOT NULL DEFAULT ''
);`
	if _, err := db.Exec(createSearchRunsQuery); err != nil {
		return fmt.Errorf("error creating search_runs table: %v", err)
	}

	indexAndSeedQuery := `
	CREATE INDEX IF NOT EXISTS idx_jobs_user ON jobs(user_id, found_at);
	CREATE INDEX IF NOT EXISTS idx_apps_user ON applications(user_id, applied_date);
	INSERT OR IGNORE INTO users(id) VALUES (1);
	INSERT OR IGNORE INTO user_settings(user_id) VALUES (1);`
	if _, err := db.Exec(indexAndSeedQuery); err != nil {
		return fmt.Errorf("error creating indexes: %v", err)
	}

	// Columns added after the first release (skipped when they already exist).
	for _, m := range []string{
		`ALTER TABLE user_settings ADD COLUMN hide_senior INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE jobs ADD COLUMN min_years INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE jobs ADD COLUMN in_country INTEGER NOT NULL DEFAULT -1`,
		`ALTER TABLE user_settings ADD COLUMN only_country INTEGER NOT NULL DEFAULT 1`,
		// company contacts (official website, LinkedIn page, HR emails found on the company site)
		`ALTER TABLE jobs ADD COLUMN company_website TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE jobs ADD COLUMN company_linkedin TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE jobs ADD COLUMN contact_emails TEXT NOT NULL DEFAULT '[]'`,
		`ALTER TABLE jobs ADD COLUMN contacts_checked INTEGER NOT NULL DEFAULT 0`,
		// the latest search that found the job (Jobs page: "results of this search")
		`ALTER TABLE jobs ADD COLUMN last_run_id INTEGER NOT NULL DEFAULT 0`,
	} {
		if _, err := db.Exec(m); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return fmt.Errorf("error upgrading tables: %v", err)
		}
	}

	log.Println("tables ready")
	return nil
}
