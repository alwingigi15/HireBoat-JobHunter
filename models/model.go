package models

import "encoding/json"

// ---------------- Accounts (login / register) ----------------

// User is an account. The password is only stored as a bcrypt hash and never sent to the browser.
type User struct {
	Id           int64  `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"created_at"`
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// ---------------- Profile & settings ----------------

type Settings struct {
	FullName        string   `json:"full_name"`
	Email           string   `json:"email"`
	Phone           string   `json:"phone"`
	LinkedInURL     string   `json:"linkedin_url"`
	JobTitles       string   `json:"job_titles"`
	Locations       string   `json:"locations"`
	ExperienceYears int      `json:"experience_years"`
	AutoSearch      bool     `json:"auto_search"`
	HideSenior      bool     `json:"hide_senior"`  // hide jobs that need much more experience than you have
	OnlyCountry     bool     `json:"only_country"` // only jobs located in your country (e.g. India)
	FollowupDays1   int      `json:"followup_days_1"`
	FollowupDays2   int      `json:"followup_days_2"`
	Signature       string   `json:"signature"`
	SuggestedTitles []string `json:"suggested_titles,omitempty"` // read-only: titles suggested from your résumé
}

type Schedule struct {
	Morning  string `json:"morning"`
	Evening  string `json:"evening"`
	Timezone string `json:"timezone"`
}

type Features struct {
	JobSources     []string `json:"job_sources"`
	Schedule       Schedule `json:"schedule"`
	MatchThreshold float64  `json:"match_threshold"`
	Country        string   `json:"country"`
}

// Profile is what the app shows in the sidebar and uses to decide the first screen.
type Profile struct {
	Name      string   `json:"name"`
	Email     string   `json:"email"`
	HasResume bool     `json:"has_resume"`
	Features  Features `json:"features"`
}

// ---------------- Résumé ----------------

type Resume struct {
	Id        int64    `json:"id"`
	Version   int      `json:"version"`
	Filename  string   `json:"filename"`
	Content   string   `json:"content,omitempty"`
	Skills    []string `json:"skills"`
	Note      string   `json:"note"`
	IsCurrent bool     `json:"is_current"`
	CreatedAt string   `json:"created_at"`
	HasFile   bool     `json:"has_file"`
	FilePath  string   `json:"-"`
}

// ResumeUpdateRequest creates a new résumé version from edited text and/or newly learned skills.
type ResumeUpdateRequest struct {
	Content   string   `json:"content"`
	Note      string   `json:"note"`
	AddSkills []string `json:"add_skills"`
}

// ---------------- Jobs ----------------

type Job struct {
	Id            int64    `json:"id"`
	Source        string   `json:"source"`
	Title         string   `json:"title"`
	Company       string   `json:"company"`
	Location      string   `json:"location"`
	Description   string   `json:"description,omitempty"`
	URL           string   `json:"url"`
	ApplyEmail    string   `json:"apply_email"`
	PostedAt      string   `json:"posted_at"`
	MatchScore    float64  `json:"match_score"`
	MatchedSkills []string `json:"matched_skills"`
	MissingSkills []string `json:"missing_skills"`
	Status        string   `json:"status"`
	FoundAt       string   `json:"found_at"`
	HasTailored   bool     `json:"has_tailored"`
	HasPrep       bool     `json:"has_prep"`
	MinYears      int      `json:"min_years"`
}

// JobFilter is the Jobs page filter bar.
type JobFilter struct {
	Status      string // "" = everything except ignored, "all" = everything
	Source      string
	Query       string // title / company / location contains
	MinScore    float64
	HasEmail    bool
	SortByDate  bool
	RunId       int64 // only the jobs found by one search
	OnlyCountry bool  // only jobs in your country (jobs you applied to are always kept)
}

type JobList struct {
	Jobs    []*Job   `json:"jobs"`
	Sources []string `json:"sources"`
}

// JobRequest is a job you found yourself (LinkedIn post, WhatsApp group, newspaper…).
type JobRequest struct {
	Title       string `json:"title"`
	Company     string `json:"company"`
	Location    string `json:"location"`
	Description string `json:"description"`
	URL         string `json:"url"`
	ApplyEmail  string `json:"apply_email"`
	Source      string `json:"source"`
}

// JobUpdateRequest changes some fields of a job (nil = leave unchanged).
type JobUpdateRequest struct {
	Status          *string `json:"status"`
	ApplyEmail      *string `json:"apply_email"`
	CompanyWebsite  *string `json:"company_website"`
	CompanyLinkedIn *string `json:"company_linkedin"`
}

// JDSkill is a skill the job description asks for.
type JDSkill struct {
	Name     string   `json:"name"`
	Aliases  []string `json:"aliases"`
	Mentions int      `json:"mentions"`
}

// JobDetail is everything the job page needs.
type JobDetail struct {
	Job           *Job             `json:"job"`
	JDSkills      []JDSkill        `json:"jd_skills"`
	KeyPoints     []string         `json:"key_points"`
	Contacts      *CompanyContacts `json:"contacts"`
	Tailored      *Tailored        `json:"tailored,omitempty"`
	TailoredError string           `json:"tailored_error,omitempty"`
	PrepId        *int64           `json:"prep_id,omitempty"`
	ApplicationId *int64           `json:"application_id,omitempty"`
}

// Tailored is the résumé made for one job.
type Tailored struct {
	Id        int64    `json:"id"`
	JobId     int64    `json:"job_id"`
	Content   string   `json:"content"`
	Changes   []string `json:"changes"`
	CreatedAt string   `json:"created_at"`
	PDFPath   string   `json:"-"`
}

type TailoredUpdateRequest struct {
	Content string `json:"content"`
}

// ---------------- Search ----------------

// SearchOptions are the roles, places and experience typed in the search box on the Jobs page.
// Empty fields fall back to your Settings. Save = also store them in Settings (used by automatic searches).
type SearchOptions struct {
	Roles           []string `json:"roles"`
	Locations       []string `json:"locations"`
	ExperienceYears *int     `json:"experience_years"`
	Save            bool     `json:"save"`
}

type SearchResult struct {
	Found     int            `json:"found"`
	Matched   int            `json:"matched"`
	New       int            `json:"new"`
	TooSenior int            `json:"too_senior"`      // hidden because they need much more experience
	Outside   int            `json:"outside_country"` // skipped because they are not located in your country
	BySource  map[string]int `json:"by_source"`       // matching jobs per source
	Errors    []string       `json:"errors"`
	RunId     int64          `json:"run_id"` // jobs found by this search have jobs.last_run_id = RunId
}

type SearchRun struct {
	Id         int64  `json:"id"`
	Trigger    string `json:"trigger"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
	Found      int    `json:"found"`
	Matched    int    `json:"matched"`
	NewJobs    int    `json:"new_jobs"`
	Errors     string `json:"errors"`
}

// ---------------- Emails & company contacts ----------------

// EmailText is a ready-to-copy email (you send it yourself from Gmail/Outlook).
type EmailText struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type EmailRequest struct {
	Resume string `json:"resume"` // unsaved résumé text the email should follow (optional)
}

// ContactEmail is one address you could send your résumé to.
type ContactEmail struct {
	Address string `json:"address"`
	Kind    string `json:"kind"`   // "hr", "general", "person", "guess"
	Source  string `json:"source"` // where it was found, e.g. "job post", "acme.com/careers"
}

// CompanyContacts is how to reach a job's company directly.
type CompanyContacts struct {
	Website  string         `json:"website"`
	LinkedIn string         `json:"linkedin"`
	Emails   []ContactEmail `json:"emails"`
	Notes    []string       `json:"notes"`
	Checked  bool           `json:"checked"`
}

// ---------------- Applications sheet ----------------

type Application struct {
	Id             int64   `json:"id"`
	JobId          *int64  `json:"job_id"`
	Company        string  `json:"company"`
	Role           string  `json:"role"`
	CompanyEmail   string  `json:"company_email"`
	Location       string  `json:"location"`
	Source         string  `json:"source"`
	JobURL         string  `json:"job_url"`
	AppliedDate    string  `json:"applied_date"`
	Method         string  `json:"method"`
	Status         string  `json:"status"`
	FollowupCount  int     `json:"followup_count"`
	LastFollowupAt *string `json:"last_followup_at"`
	Notes          string  `json:"notes"`
	DaysSince      int     `json:"days_since"`
}

// MarkAppliedRequest: method is "email" or "portal".
type MarkAppliedRequest struct {
	Method string `json:"method"`
	Email  string `json:"email"`
}

type FollowupCandidate struct {
	ApplicationId int64  `json:"application_id"`
	Company       string `json:"company"`
	Role          string `json:"role"`
	CompanyEmail  string `json:"company_email"`
	AppliedDate   string `json:"applied_date"`
	DaysAgo       int    `json:"days_ago"`
	FollowupCount int    `json:"followup_count"`
	Bucket        string `json:"bucket,omitempty"` // "1 week" or "2 weeks"
}

// ---------------- Interview prep ----------------

type InterviewPrepSummary struct {
	Id            int64  `json:"id"`
	JobId         int64  `json:"job_id"`
	Company       string `json:"company"`
	Role          string `json:"role"`
	CreatedAt     string `json:"created_at"`
	JobStatus     string `json:"job_status"`
	QuestionCount int64  `json:"question_count"`
}

type InterviewPrep struct {
	Id        int64           `json:"id"`
	JobId     int64           `json:"job_id"`
	Company   string          `json:"company"`
	Role      string          `json:"role"`
	CreatedAt string          `json:"created_at"`
	Content   json.RawMessage `json:"content"`
}

// ---------------- Dashboard ----------------

type DashboardTotals struct {
	JobsFound        int     `json:"jobs_found"`
	JobsFoundToday   int     `json:"jobs_found_today"`
	AppliedTotal     int     `json:"applied_total"`
	AppliedToday     int     `json:"applied_today"`
	AppliedThisWeek  int     `json:"applied_this_week"`
	AppliedLastWeek  int     `json:"applied_last_week"`
	FoundThisWeek    int     `json:"found_this_week"`
	FoundLastWeek    int     `json:"found_last_week"`
	Responses        int     `json:"responses"`
	Interviews       int     `json:"interviews"`
	Offers           int     `json:"offers"`
	TailoredResumes  int     `json:"tailored_resumes"`
	InterviewPreps   int     `json:"interview_preps"`
	AwaitingResponse int     `json:"awaiting_response"`
	ResponseRate     float64 `json:"response_rate"`
	InterviewRate    float64 `json:"interview_rate"`
	OfferRate        float64 `json:"offer_rate"`
}

type DashboardDay struct {
	Date    string `json:"date"`
	Applied int    `json:"applied"`
	Found   int    `json:"found"`
}

type DashboardWeek struct {
	WeekStart  string `json:"week_start"`
	Label      string `json:"label"`
	Applied    int    `json:"applied"`
	Found      int    `json:"found"`
	Interviews int    `json:"interviews"`
}

type NameValue struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type TopMatch struct {
	Id         int64   `json:"id"`
	Title      string  `json:"title"`
	Company    string  `json:"company"`
	Location   string  `json:"location"`
	Source     string  `json:"source"`
	MatchScore float64 `json:"match_score"`
	Status     string  `json:"status"`
}

type LastSearch struct {
	Trigger   string `json:"trigger"`
	StartedAt string `json:"started_at"`
	Found     int    `json:"found"`
	NewJobs   int    `json:"new_jobs"`
}

type Dashboard struct {
	Totals          DashboardTotals     `json:"totals"`
	Daily           []DashboardDay      `json:"daily"`
	Weekly          []DashboardWeek     `json:"weekly"`
	StatusBreakdown []NameValue         `json:"status_breakdown"`
	SourceBreakdown []NameValue         `json:"source_breakdown"`
	Followups1Week  []FollowupCandidate `json:"followups_1_week"`
	Followups2Weeks []FollowupCandidate `json:"followups_2_weeks"`
	FollowupsDue    int                 `json:"followups_due"`
	FollowupDays    []int               `json:"followup_days"`
	TopMatches      []TopMatch          `json:"top_matches"`
	LastSearch      *LastSearch         `json:"last_search"`
}
