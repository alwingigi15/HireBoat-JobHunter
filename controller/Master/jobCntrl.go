package controller

import (
	"net/http"
	"strconv"
	"strings"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	mservice "hireboat/service"
	"hireboat/utils"
)

type JobHandler struct {
}

// FetchJobsHandler: GET /api/jobs?status=&source=&q=&min_score=&has_email=1&sort=date&run=
func (h *JobHandler) FetchJobsHandler(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := models.JobFilter{
		Status:     q.Get("status"),
		Source:     q.Get("source"),
		Query:      strings.TrimSpace(q.Get("q")),
		HasEmail:   q.Get("has_email") == "1",
		SortByDate: q.Get("sort") == "date",
	}
	if v, err := strconv.ParseFloat(q.Get("min_score"), 64); err == nil {
		filter.MinScore = v
	}
	if v, err := strconv.ParseInt(q.Get("run"), 10, 64); err == nil {
		filter.RunId = v
	}

	JobService := mservice.JobServiceInterface(&mservice.JobService{})
	list, err := JobService.FetchJobs(utils.GetUserId(r), filter)
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch jobs", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Jobs fetched successfully", list, http.StatusOK)
}

// AddNewJobHandler: POST /api/jobs – a job you found yourself.
func (h *JobHandler) AddNewJobHandler(w http.ResponseWriter, r *http.Request) {
	objReq := models.JobRequest{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	JobService := mservice.JobServiceInterface(&mservice.JobService{})
	id, err := JobService.AddNewJob(utils.GetUserId(r), &objReq)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "New job is added successfully", map[string]int64{"id": id}, http.StatusCreated)
}

// GetJobByidHandler: GET /api/jobs/{id} – job, its résumé (made the first time), key points, skills and contacts.
func (h *JobHandler) GetJobByidHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	JobService := mservice.JobServiceInterface(&mservice.JobService{})
	detail, err := JobService.GetJobDetail(utils.GetUserId(r), id)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusNotFound)
		return
	}
	utils.SuccessResponse(w, "Job fetched successfully", detail, http.StatusOK)
}

// UpdateJobHandler: PATCH /api/jobs/{id} – status, HR email, company website / LinkedIn.
func (h *JobHandler) UpdateJobHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	objReq := models.JobUpdateRequest{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	JobService := mservice.JobServiceInterface(&mservice.JobService{})
	if err := JobService.UpdateJob(utils.GetUserId(r), id, &objReq); err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Successfully updated job", map[string]string{"status": "ok"}, http.StatusOK)
}

// SearchJobsHandler: POST /api/jobs/search – search now.
// Optional body: {"roles": [...], "locations": [...], "experience_years": 2, "save": false} (empty = your Settings).
func (h *JobHandler) SearchJobsHandler(w http.ResponseWriter, r *http.Request) {
	objReq := models.SearchOptions{}
	if r.ContentLength != 0 {
		if err := utils.DecodeBody(r, &objReq); err != nil {
			utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
			return
		}
	}

	SearchService := mservice.SearchServiceInterface(&mservice.SearchService{})
	result, err := SearchService.RunSearch(r.Context(), utils.GetUserId(r), "manual", &objReq)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Search finished", result, http.StatusOK)
}

// FetchSearchRunsHandler: GET /api/search-runs – the last 20 searches.
func (h *JobHandler) FetchSearchRunsHandler(w http.ResponseWriter, r *http.Request) {
	SearchRunRepo := mrepo.SearchRunRepositoryInterface(&mrepo.SearchRunRepository{})
	runs, err := SearchRunRepo.FetchSearchRuns(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "Failed to fetch searches", http.StatusInternalServerError)
		return
	}
	utils.SuccessResponse(w, "Searches fetched successfully", runs, http.StatusOK)
}

// RebuildResumeHandler: POST /api/jobs/{id}/tailor – rebuild the job's résumé from the master résumé (drops edits).
func (h *JobHandler) RebuildResumeHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	TailorService := mservice.TailorServiceInterface(&mservice.TailorService{})
	tailored, err := TailorService.TailorResume(utils.GetUserId(r), id)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Resume rebuilt successfully", tailored, http.StatusOK)
}

// JobEmailHandler: GET /api/jobs/{id}/email, or POST {"resume": "..."} to follow unsaved résumé edits.
func (h *JobHandler) JobEmailHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	objReq := models.EmailRequest{}
	if r.Method == http.MethodPost {
		if err := utils.DecodeBody(r, &objReq); err != nil {
			utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
			return
		}
	}

	EmailService := mservice.EmailServiceInterface(&mservice.EmailService{})
	email, err := EmailService.ApplicationEmail(utils.GetUserId(r), id, objReq.Resume)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Email ready", email, http.StatusOK)
}

// FindContactsHandler: POST /api/jobs/{id}/contacts?force=1 – company website, HR emails, LinkedIn page.
func (h *JobHandler) FindContactsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	ContactService := mservice.ContactServiceInterface(&mservice.ContactService{})
	contacts, err := ContactService.FindContacts(r.Context(), utils.GetUserId(r), id, r.URL.Query().Get("force") == "1")
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Contacts found", contacts, http.StatusOK)
}

// MarkAppliedHandler: POST /api/jobs/{id}/mark-applied – {"method": "email" | "portal", "email": "..."}.
func (h *JobHandler) MarkAppliedHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	objReq := models.MarkAppliedRequest{}
	utils.DecodeBody(r, &objReq) // empty body = applied on the website

	ApplicationService := mservice.ApplicationServiceInterface(&mservice.ApplicationService{})
	appId, err := ApplicationService.RecordApplication(utils.GetUserId(r), id, strings.TrimSpace(objReq.Email), objReq.Method)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Added to your Applications Sheet", map[string]int64{"application_id": appId}, http.StatusOK)
}

// InterviewPrepHandler: POST /api/jobs/{id}/interview-prep – (re)build interview questions & answers.
func (h *JobHandler) InterviewPrepHandler(w http.ResponseWriter, r *http.Request) {
	id, err := utils.GetIdFromVars(r)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}

	InterviewService := mservice.InterviewServiceInterface(&mservice.InterviewService{})
	prepId, err := InterviewService.GenerateInterviewPrep(utils.GetUserId(r), id)
	if err != nil {
		utils.HandleError(w, err, "", http.StatusBadRequest)
		return
	}
	utils.SuccessResponse(w, "Interview questions ready", map[string]int64{"id": prepId}, http.StatusOK)
}
