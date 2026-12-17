package config

import (
	"log"
	"os"
	"sync"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Host     string `mapstructure:"HOST"` // 127.0.0.1 = only this computer can open the app
	Port     string `mapstructure:"PORT"`
	DataDir  string `mapstructure:"DATA_DIR"` // uploaded résumés and generated PDFs
	Timezone string `mapstructure:"TIMEZONE"`

	// PostgreSQL – every account, job, résumé, application… is stored here
	DBHost     string `mapstructure:"DB_HOST"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	DBPort     string `mapstructure:"DB_PORT"`
	SSLMode    string `mapstructure:"SSL_MODE"`

	// Login: set COOKIE_SECURE=true when HireBoat is served over https
	CookieSecure bool `mapstructure:"COOKIE_SECURE"`
	// lax (default, frontend and API on the same site / proxied) or none (frontend calls the API on another domain)
	CookieSameSite string `mapstructure:"COOKIE_SAMESITE"`
	// comma-separated websites allowed to call the API directly from the browser, e.g. https://hireboat.vercel.app
	AllowedOrigins string `mapstructure:"ALLOWED_ORIGINS"`

	// Job sources (all free)
	JSearchKey      string `mapstructure:"JSEARCH_API_KEY"` // RapidAPI key for JSearch (LinkedIn, Indeed, Naukri, Glassdoor via Google for Jobs)
	AdzunaAppID     string `mapstructure:"ADZUNA_APP_ID"`
	AdzunaAppKey    string `mapstructure:"ADZUNA_APP_KEY"`
	AdzunaCountry   string `mapstructure:"ADZUNA_COUNTRY"`
	EnableRemotive  bool   `mapstructure:"ENABLE_REMOTIVE"`
	EnableHimalayas bool   `mapstructure:"ENABLE_HIMALAYAS"` // free, no key – remote jobs open to candidates in Country
	EnableJobicy    bool   `mapstructure:"ENABLE_JOBICY"`    // free, no key – remote jobs
	Country         string `mapstructure:"COUNTRY"`          // your country, used to keep only jobs you can apply for (e.g. India)

	// Automatic searches (cron format, evaluated in Timezone)
	MorningCron string `mapstructure:"MORNING_CRON"`
	EveningCron string `mapstructure:"EVENING_CRON"`

	MatchThreshold float64 `mapstructure:"MATCH_THRESHOLD"` // 0..1 – minimum skill-match score to keep a job
}

var (
	loadOnce  sync.Once
	appConfig *Config
	loadErr   error
	locOnce   sync.Once
	location  *time.Location
)

// LoadConfig reads .env (optional) and environment variables. It is read once and then reused.
func LoadConfig() (*Config, error) {
	loadOnce.Do(func() {
		appConfig, loadErr = readConfig()
	})
	return appConfig, loadErr
}

func readConfig() (*Config, error) {
	v := viper.New()
	defaults := map[string]any{
		"HOST": "127.0.0.1", "PORT": "8082", "DATA_DIR": "./data", "TIMEZONE": "Asia/Kolkata",
		"DB_HOST": "localhost", "DB_USER": "postgres", "DB_PASSWORD": "", "DB_NAME": "hire_boat", "DB_PORT": "5432", "SSL_MODE": "disable",
		"COOKIE_SECURE": false, "COOKIE_SAMESITE": "lax",
		"ALLOWED_ORIGINS": "http://localhost:5173,http://127.0.0.1:5173",
		"JSEARCH_API_KEY": "", "ADZUNA_APP_ID": "", "ADZUNA_APP_KEY": "", "ADZUNA_COUNTRY": "in",
		"ENABLE_REMOTIVE": true, "ENABLE_HIMALAYAS": true, "ENABLE_JOBICY": true, "COUNTRY": "India",
		"MORNING_CRON": "0 8 * * *", "EVENING_CRON": "0 18 * * *", "MATCH_THRESHOLD": 0.35,
	}
	for k, d := range defaults {
		v.SetDefault(k, d) // also makes viper read the environment variable with the same name
	}
	v.AutomaticEnv()

	// .env is optional: HireBoat works without it (free job sources, default settings).
	if _, err := os.Stat(".env"); err == nil {
		v.SetConfigFile(".env")
		v.SetConfigType("env")
		if err := v.ReadInConfig(); err != nil {
			return nil, err
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Location is the time zone used for "today", the dashboard and the automatic searches.
func Location() *time.Location {
	locOnce.Do(func() {
		location = time.UTC
		if cfg, err := LoadConfig(); err == nil {
			if l, err := time.LoadLocation(cfg.Timezone); err == nil {
				location = l
			} else {
				log.Printf("invalid TIMEZONE %q, using UTC", cfg.Timezone)
			}
		}
	})
	return location
}
