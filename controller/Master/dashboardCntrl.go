package controller

import (
	"net/http"

	mservice "hireboat/service"
	"hireboat/utils"
)

type DashboardHandler struct {
}

// GetDashboardHandler: GET /api/dashboard – everything the dashboard page shows, in one call.
func (h *DashboardHandler) GetDashboardHandler(w http.ResponseWriter, r *http.Request) {
	DashboardService := mservice.DashboardServiceInterface(&mservice.DashboardService{})
	dashboard, err := DashboardService.GetDashboard(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "Failed to load dashboard", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Dashboard fetched successfully", dashboard, http.StatusOK)
}
