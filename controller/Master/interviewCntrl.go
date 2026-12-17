package controller

import (
	"net/http"

	mrepo "hireboat/repo/masters"
	"hireboat/utils"
)

// InterviewHandler serves the interview questions & answers pages.
type InterviewHandler struct {
}

// FetchInterviewPrepHandler: GET /api/interview-preps
func (h *InterviewHandler) FetchInterviewPrepHandler(w http.ResponseWriter, r *http.Request) {
	InterviewRepo := mrepo.InterviewRepositoryInterface(&mrepo.InterviewRepository{})
	preps, err := InterviewRepo.FetchInterviewPreps(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch interview preparations", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Interview preparations fetched successfully", preps, http.StatusOK)
}

// GetInterviewPrepByidHandler: GET /api/interview-preps/{id}
func (h *InterviewHandler) GetInterviewPrepByidHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	InterviewRepo := mrepo.InterviewRepositoryInterface(&mrepo.InterviewRepository{})
	prep, err := InterviewRepo.GetInterviewPrepByid(utils.GetUserId(r), id)
	if err != nil {
		utils.HandleError(w, err, "not found", http.StatusNotFound)
		return
	}
	utils.SuccessResponse(w, "Interview preparation fetched successfully", prep, http.StatusOK)
}

// DeleteInterviewPrepHandler: DELETE /api/interview-preps/{id}
func (h *InterviewHandler) DeleteInterviewPrepHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	InterviewRepo := mrepo.InterviewRepositoryInterface(&mrepo.InterviewRepository{})
	if err := InterviewRepo.DeleteInterviewPrep(utils.GetUserId(r), id); err != nil {
		utils.HandleError(w, err, "Failed to delete interview preparation", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Successfully deleted interview preparation", nil, http.StatusOK)
}
