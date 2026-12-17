package repo

import (
	"log"

	"hireboat/config"
	"hireboat/models"
	"hireboat/utils"
)

type SettingsRepositoryInterface interface {
	GetSettings(userId int64) (*models.Settings, error)
	UpdateSettings(userId int64, st *models.Settings) error
	FetchAutoSearchUserIds() ([]int64, error)
}

type SettingsRepository struct {
}

func (r *SettingsRepository) GetSettings(userId int64) (*models.Settings, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	// Every account gets a settings row when it registers; this also covers older accounts without one.
	myDb.Exec(`INSERT INTO user_settings (user_id) VALUES ($1) ON CONFLICT (user_id) DO NOTHING`, userId)

	var st models.Settings
	var autoSearch, hideSenior, onlyCountry int
	query := `SELECT full_name, email, phone, linkedin_url, job_titles, locations, experience_years, auto_search, hide_senior, only_country,
		followup_days_1, followup_days_2, signature FROM user_settings WHERE user_id = $1`
	err = myDb.QueryRow(query, userId).Scan(&st.FullName, &st.Email, &st.Phone, &st.LinkedInURL, &st.JobTitles, &st.Locations,
		&st.ExperienceYears, &autoSearch, &hideSenior, &onlyCountry, &st.FollowupDays1, &st.FollowupDays2, &st.Signature)
	if err != nil {
		log.Println("Error fetching settings:", err)
		return nil, err
	}
	st.AutoSearch, st.HideSenior, st.OnlyCountry = autoSearch == 1, hideSenior == 1, onlyCountry == 1
	return &st, nil
}

func (r *SettingsRepository) UpdateSettings(userId int64, st *models.Settings) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}

	query := `UPDATE user_settings SET full_name = $1, email = $2, phone = $3, linkedin_url = $4, job_titles = $5, locations = $6,
		experience_years = $7, auto_search = $8, hide_senior = $9, only_country = $10, followup_days_1 = $11, followup_days_2 = $12, signature = $13
		WHERE user_id = $14`
	_, err = myDb.Exec(query, st.FullName, st.Email, st.Phone, st.LinkedInURL, st.JobTitles, st.Locations, st.ExperienceYears,
		utils.BoolToInt(st.AutoSearch), utils.BoolToInt(st.HideSenior), utils.BoolToInt(st.OnlyCountry),
		st.FollowupDays1, st.FollowupDays2, st.Signature, userId)
	if err != nil {
		log.Println("Error updating settings:", err)
		return err
	}
	return nil
}

// FetchAutoSearchUserIds lists the accounts that want the automatic morning/evening searches.
func (r *SettingsRepository) FetchAutoSearchUserIds() ([]int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return nil, err
	}
	rows, err := myDb.Query(`SELECT user_id FROM user_settings WHERE auto_search = 1 ORDER BY user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids, rows.Err()
}
