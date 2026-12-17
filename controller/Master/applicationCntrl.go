package controller

import (
	"fmt"
	"net/http"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	mservice "hireboat/service"
	"hireboat/utils"
)

// ApplicationHandler serves your Applications Sheet and follow-ups.
type ApplicationHandler struct {
}

// FetchApplicationHandler: GET /api/applications?status=
func (h *ApplicationHandler) FetchApplicationHandler(w http.ResponseWriter, r *http.Request) {
	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	list, err := ApplicationRepo.FetchApplications(utils.GetUserId(r), r.URL.Query().Get("status"))
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch applications", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Applications fetched successfully", list, http.StatusOK)
}

// AddNewApplicationHandler: POST /api/applications – a row you add yourself.
func (h *ApplicationHandler) AddNewApplicationHandler(w http.ResponseWriter, r *http.Request) {
	objReq := models.Application{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	ApplicationService := mservice.ApplicationServiceInterface(&mservice.ApplicationService{})
	id, err := ApplicationService.AddNewApplication(utils.GetUserId(r), &objReq)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "New application is added successfully", map[string]int64{"id": id}, http.StatusCreated)
}

// UpdateApplicationHandler: PUT /api/applications/{id}
func (h *ApplicationHandler) UpdateApplicationHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	objReq := models.Application{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	ApplicationService := mservice.ApplicationServiceInterface(&mservice.ApplicationService{})
	if err := ApplicationService.UpdateApplication(utils.GetUserId(r), id, &objReq); err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Successfully updated application", map[string]string{"status": "ok"}, http.StatusOK)
}

// DeleteApplicationHandler: DELETE /api/applications/{id}
func (h *ApplicationHandler) DeleteApplicationHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	ApplicationRepo := mrepo.ApplicationRepositoryInterface(&mrepo.ApplicationRepository{})
	if err := ApplicationRepo.DeleteApplication(utils.GetUserId(r), id); err != nil {
		utils.HandleError(w, err, "Failed to delete application", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Successfully deleted application", nil, http.StatusOK)
}

// ExportApplicationHandler: GET /api/applications/export (Excel) or ?format=csv
func (h *ApplicationHandler) ExportApplicationHandler(w http.ResponseWriter, r *http.Request) {
	ApplicationService := mservice.ApplicationServiceInterface(&mservice.ApplicationService{})
	stamp := utils.Today()

	if r.URL.Query().Get("format") == "csv" {
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="HireBoat_Applications_%s.csv"`, stamp))
		if err := ApplicationService.ExportCSV(utils.GetUserId(r), w); err != nil {
			utils.HandleError(w, err, "Failed to export applications", http.StatusInternalServerError)
		}
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="HireBoat_Applications_%s.xlsx"`, stamp))
	if err := ApplicationService.ExportExcel(utils.GetUserId(r), w); err != nil {
		utils.HandleError(w, err, "Failed to export applications", http.StatusInternalServerError)
	}
}

// FollowupEmailHandler: GET /api/applications/{id}/followup-email – 1st or 2nd follow-up text.
func (h *ApplicationHandler) FollowupEmailHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	EmailService := mservice.EmailServiceInterface(&mservice.EmailService{})
	email, err := EmailService.FollowupEmail(utils.GetUserId(r), id)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Follow-up email ready", email, http.StatusOK)
}

// FollowupSentHandler: POST /api/applications/{id}/followup-sent – after you sent the follow-up yourself.
func (h *ApplicationHandler) FollowupSentHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	ApplicationService := mservice.ApplicationServiceInterface(&mservice.ApplicationService{})
	if err := ApplicationService.MarkFollowupSent(utils.GetUserId(r), id); err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Follow-up saved", map[string]string{"status": "ok"}, http.StatusOK)
}

// FollowupDueHandler: GET /api/followups/due
func (h *ApplicationHandler) FollowupDueHandler(w http.ResponseWriter, r *http.Request) {
	ApplicationService := mservice.ApplicationServiceInterface(&mservice.ApplicationService{})
	due, err := ApplicationService.FollowupDue(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch follow-ups", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Follow-ups fetched successfully", due, http.StatusOK)
}
