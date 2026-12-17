package controller

import (
	"fmt"
	"io"
	"net/http"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	mservice "hireboat/service"
	"hireboat/utils"
)

type ResumeHandler struct {
}

// FetchResumeHandler: GET /api/resumes – every version of your master résumé.
func (h *ResumeHandler) FetchResumeHandler(w http.ResponseWriter, r *http.Request) {
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	resumes, err := ResumeRepo.FetchResumes(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch resumes", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Resumes fetched successfully", resumes, http.StatusOK)
}

// GetCurrentResumeHandler: GET /api/resumes/current – data is null when no résumé was uploaded yet.
func (h *ResumeHandler) GetCurrentResumeHandler(w http.ResponseWriter, r *http.Request) {
	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	current, err := ResumeRepo.GetCurrentResume(utils.GetUserId(r))
	if err != nil {
		utils.SuccessResponse(w, "No resume uploaded yet", nil, http.StatusOK)
		return
	}
	utils.SuccessResponse(w, "Resume fetched successfully", current, http.StatusOK)
}

// UploadResumeHandler: POST /api/resumes/upload (form field "file": PDF, DOCX or TXT, max 10 MB).
func (h *ResumeHandler) UploadResumeHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		utils.HandleError(w, err, "file too large (max 10 MB)", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		utils.HandleError(w, err, "choose a file to upload", http.StatusBadRequest)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		utils.HandleError(w, err, "Failed to read the file", http.StatusBadRequest)
		return
	}

	ResumeService := mservice.ResumeServiceInterface(&mservice.ResumeService{})
	current, err := ResumeService.UploadResume(utils.GetUserId(r), header.Filename, data)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Resume uploaded successfully", current, http.StatusCreated)
}

// UpdateResumeHandler: POST /api/resumes/update – new version from edited text and/or new skills.
func (h *ResumeHandler) UpdateResumeHandler(w http.ResponseWriter, r *http.Request) {
	objReq := models.ResumeUpdateRequest{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	ResumeService := mservice.ResumeServiceInterface(&mservice.ResumeService{})
	current, err := ResumeService.UpdateResume(utils.GetUserId(r), &objReq)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Resume updated successfully", current, http.StatusOK)
}

// ActivateResumeHandler: POST /api/resumes/{id}/activate – go back to an older version.
func (h *ResumeHandler) ActivateResumeHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	found, err := ResumeRepo.ActivateResume(utils.GetUserId(r), id)
	if err != nil {
		utils.HandleError(w, err, "Failed to activate resume", http.StatusInternalServerError)
		return
	}
	if !found {
		utils.HandleError(w, nil, "résumé not found", http.StatusNotFound)
		return
	}
	h.GetCurrentResumeHandler(w, r)
}

// DownloadResumeHandler: GET /api/resumes/{id}/download – the uploaded file (or the text if it was edited in the app).
func (h *ResumeHandler) DownloadResumeHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	ResumeRepo := mrepo.ResumeRepositoryInterface(&mrepo.ResumeRepository{})
	res, err := ResumeRepo.GetResumeByid(utils.GetUserId(r), id)
	if err != nil {
		utils.HandleError(w, err, "not found", http.StatusNotFound)
		return
	}
	if res.FilePath == "" {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="resume.txt"`)
		w.Write([]byte(res.Content))
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", res.Filename))
	http.ServeFile(w, r, res.FilePath)
}
