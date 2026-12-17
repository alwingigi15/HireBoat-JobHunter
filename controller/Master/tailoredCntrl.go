package controller

import (
	"fmt"
	"net/http"
	"path/filepath"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	mservice "hireboat/service"
	"hireboat/utils"
)

// TailoredHandler serves the résumé made for one job.
type TailoredHandler struct {
}

// UpdateTailoredHandler: PUT /api/tailored/{id} – save your edits and regenerate the PDF.
func (h *TailoredHandler) UpdateTailoredHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	objReq := models.TailoredUpdateRequest{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	TailorService := mservice.TailorServiceInterface(&mservice.TailorService{})
	tailored, err := TailorService.UpdateTailored(utils.GetUserId(r), id, objReq.Content)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Saved. Your PDF is updated.", tailored, http.StatusOK)
}

// TailoredPDFHandler: GET /api/tailored/{id}/pdf (?download=1 to download instead of view).
func (h *TailoredHandler) TailoredPDFHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	TailoredRepo := mrepo.TailoredRepositoryInterface(&mrepo.TailoredRepository{})
	tailored, err := TailoredRepo.GetTailoredByid(utils.GetUserId(r), id)
	if err != nil || tailored.PDFPath == "" {
		utils.HandleError(w, err, "not found", http.StatusNotFound)
		return
	}
	disposition := "inline"
	if r.URL.Query().Get("download") == "1" {
		disposition = "attachment"
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("%s; filename=%q", disposition, filepath.Base(tailored.PDFPath)))
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, tailored.PDFPath)
}
