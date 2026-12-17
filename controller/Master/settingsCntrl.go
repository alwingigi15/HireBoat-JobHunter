package controller

import (
	"net/http"

	"hireboat/models"
	mservice "hireboat/service"
	"hireboat/utils"
)

type SettingsHandler struct {
}

// HealthHandler: GET /api/health
func (h *SettingsHandler) HealthHandler(w http.ResponseWriter, r *http.Request) {
	utils.SuccessResponse(w, "HireBoat is running", map[string]string{"status": "ok"}, http.StatusOK)
}

// GetProfileHandler: GET /api/me – name, whether a résumé was uploaded, job sources and schedule.
func (h *SettingsHandler) GetProfileHandler(w http.ResponseWriter, r *http.Request) {
	SettingsService := mservice.SettingsServiceInterface(&mservice.SettingsService{})
	profile, err := SettingsService.GetProfile(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch profile", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Profile fetched successfully", profile, http.StatusOK)
}

// GetSettingsHandler: GET /api/settings
func (h *SettingsHandler) GetSettingsHandler(w http.ResponseWriter, r *http.Request) {
	SettingsService := mservice.SettingsServiceInterface(&mservice.SettingsService{})
	settings, err := SettingsService.GetSettings(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch settings", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Settings fetched successfully", settings, http.StatusOK)
}

// UpdateSettingsHandler: PUT /api/settings – returns the saved settings.
func (h *SettingsHandler) UpdateSettingsHandler(w http.ResponseWriter, r *http.Request) {
	objReq := models.Settings{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	SettingsService := mservice.SettingsServiceInterface(&mservice.SettingsService{})
	if err := SettingsService.SaveSettings(utils.GetUserId(r), &objReq); err != nil {
		utils.HandleError(w, err, "Failed to update settings", http.StatusInternalServerError)
		return
	}
	h.GetSettingsHandler(w, r)
}
