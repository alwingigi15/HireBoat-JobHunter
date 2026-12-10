package repo

import (
	"log"

	"hireboat/config"
	"hireboat/models"
	"hireboat/utils"
)

type SettingsRepositoryInterface interface {
	GetSettings() (*models.Settings, error)
	UpdateSettings(*models.Settings) error
}

type SettingsRepository struct {
}

func (r *SettingsRepository) GetSettings() (*models.Settings, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}

	var st models.Settings
	var autoSearch, hideSenior, onlyCountry int
	query := `SELECT full_name, email, phone, linkedin_url, job_titles, locations, experience_years, auto_search, hide_senior, only_country,
		followup_days_1, followup_days_2, signature FROM user_settings WHERE user_id = ?`
	err = myDb.QueryRow(query, config.LocalUserID).Scan(&st.FullName, &st.Email, &st.Phone, &st.LinkedInURL, &st.JobTitles, &st.Locations,
		&st.ExperienceYears, &autoSearch, &hideSenior, &onlyCountry, &st.FollowupDays1, &st.FollowupDays2, &st.Signature)
	if err != nil {
		log.Println("Error fetching settings:", err)
		return nil, err
	}
	st.AutoSearch, st.HideSenior, st.OnlyCountry = autoSearch == 1, hideSenior == 1, onlyCountry == 1
	return &st, nil
}

func (r *SettingsRepository) UpdateSettings(st *models.Settings) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}

	query := `UPDATE user_settings SET full_name = ?, email = ?, phone = ?, linkedin_url = ?, job_titles = ?, locations = ?,
		experience_years = ?, auto_search = ?, hide_senior = ?, only_country = ?, followup_days_1 = ?, followup_days_2 = ?, signature = ?
		WHERE user_id = ?`
	_, err = myDb.Exec(query, st.FullName, st.Email, st.Phone, st.LinkedInURL, st.JobTitles, st.Locations, st.ExperienceYears,
		utils.BoolToInt(st.AutoSearch), utils.BoolToInt(st.HideSenior), utils.BoolToInt(st.OnlyCountry),
		st.FollowupDays1, st.FollowupDays2, st.Signature, config.LocalUserID)
	if err != nil {
		log.Println("Error updating settings:", err)
		return err
	}
	return nil
}
