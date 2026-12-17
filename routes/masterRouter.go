package routes

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	controller "hireboat/controller/Master"
	"hireboat/middleware"

	"github.com/gorilla/mux"
)

// MasterRoutes registers every API route under /api, then serves the built React app for all other paths.
// /api/health and /api/auth/register|login|logout are public; every other API route needs a logged-in user.
func MasterRoutes(router *mux.Router, staticDir string) {
	publicRouter := router.PathPrefix("/api").Subrouter()
	registerPublicRoutes(publicRouter, &controller.SettingsHandler{}, &controller.AuthHandler{})

	apiRouter := router.PathPrefix("/api").Subrouter()
	apiRouter.Use(middleware.RequireLogin)

	registerAuthRoutes(apiRouter, &controller.AuthHandler{})
	registerSettingsRoutes(apiRouter, &controller.SettingsHandler{})
	registerResumeRoutes(apiRouter, &controller.ResumeHandler{})
	registerJobRoutes(apiRouter, &controller.JobHandler{})
	registerTailoredRoutes(apiRouter, &controller.TailoredHandler{})
	registerApplicationRoutes(apiRouter, &controller.ApplicationHandler{})
	registerInterviewRoutes(apiRouter, &controller.InterviewHandler{})
	registerDashboardRoutes(apiRouter, &controller.DashboardHandler{})

	registerFrontend(router, staticDir)
}

func registerPublicRoutes(router *mux.Router, SettingsHandler *controller.SettingsHandler, AuthHandler *controller.AuthHandler) {
	router.Handle("/health", http.HandlerFunc(SettingsHandler.HealthHandler)).Methods("GET")
	router.Handle("/auth/register", http.HandlerFunc(AuthHandler.RegisterHandler)).Methods("POST")
	router.Handle("/auth/login", http.HandlerFunc(AuthHandler.LoginHandler)).Methods("POST")
	router.Handle("/auth/logout", http.HandlerFunc(AuthHandler.LogoutHandler)).Methods("POST")
}

func registerAuthRoutes(router *mux.Router, AuthHandler *controller.AuthHandler) {
	router.Handle("/auth/user", http.HandlerFunc(AuthHandler.CurrentUserHandler)).Methods("GET")
}

func registerSettingsRoutes(router *mux.Router, SettingsHandler *controller.SettingsHandler) {
	router.Handle("/me", http.HandlerFunc(SettingsHandler.GetProfileHandler)).Methods("GET")
	router.Handle("/settings", http.HandlerFunc(SettingsHandler.GetSettingsHandler)).Methods("GET")
	router.Handle("/settings", http.HandlerFunc(SettingsHandler.UpdateSettingsHandler)).Methods("PUT")
}

func registerResumeRoutes(router *mux.Router, ResumeHandler *controller.ResumeHandler) {
	resumeRoutes := router.PathPrefix("/resumes").Subrouter()

	resumeRoutes.Handle("", http.HandlerFunc(ResumeHandler.FetchResumeHandler)).Methods("GET")
	resumeRoutes.Handle("/current", http.HandlerFunc(ResumeHandler.GetCurrentResumeHandler)).Methods("GET")
	resumeRoutes.Handle("/upload", http.HandlerFunc(ResumeHandler.UploadResumeHandler)).Methods("POST")
	resumeRoutes.Handle("/update", http.HandlerFunc(ResumeHandler.UpdateResumeHandler)).Methods("POST")
	resumeRoutes.Handle("/{id:[0-9]+}/activate", http.HandlerFunc(ResumeHandler.ActivateResumeHandler)).Methods("POST")
	resumeRoutes.Handle("/{id:[0-9]+}/download", http.HandlerFunc(ResumeHandler.DownloadResumeHandler)).Methods("GET")
}

func registerJobRoutes(router *mux.Router, JobHandler *controller.JobHandler) {
	router.Handle("/search-runs", http.HandlerFunc(JobHandler.FetchSearchRunsHandler)).Methods("GET")

	jobRoutes := router.PathPrefix("/jobs").Subrouter()

	jobRoutes.Handle("", http.HandlerFunc(JobHandler.FetchJobsHandler)).Methods("GET")
	jobRoutes.Handle("", http.HandlerFunc(JobHandler.AddNewJobHandler)).Methods("POST")
	jobRoutes.Handle("/search", http.HandlerFunc(JobHandler.SearchJobsHandler)).Methods("POST")
	jobRoutes.Handle("/{id:[0-9]+}", http.HandlerFunc(JobHandler.GetJobByidHandler)).Methods("GET")
	jobRoutes.Handle("/{id:[0-9]+}", http.HandlerFunc(JobHandler.UpdateJobHandler)).Methods("PATCH")
	jobRoutes.Handle("/{id:[0-9]+}/tailor", http.HandlerFunc(JobHandler.RebuildResumeHandler)).Methods("POST")
	jobRoutes.Handle("/{id:[0-9]+}/email", http.HandlerFunc(JobHandler.JobEmailHandler)).Methods("GET", "POST")
	jobRoutes.Handle("/{id:[0-9]+}/contacts", http.HandlerFunc(JobHandler.FindContactsHandler)).Methods("POST")
	jobRoutes.Handle("/{id:[0-9]+}/mark-applied", http.HandlerFunc(JobHandler.MarkAppliedHandler)).Methods("POST")
	jobRoutes.Handle("/{id:[0-9]+}/interview-prep", http.HandlerFunc(JobHandler.InterviewPrepHandler)).Methods("POST")
}

func registerTailoredRoutes(router *mux.Router, TailoredHandler *controller.TailoredHandler) {
	tailoredRoutes := router.PathPrefix("/tailored").Subrouter()

	tailoredRoutes.Handle("/{id:[0-9]+}", http.HandlerFunc(TailoredHandler.UpdateTailoredHandler)).Methods("PUT")
	tailoredRoutes.Handle("/{id:[0-9]+}/pdf", http.HandlerFunc(TailoredHandler.TailoredPDFHandler)).Methods("GET")
}

func registerApplicationRoutes(router *mux.Router, ApplicationHandler *controller.ApplicationHandler) {
	router.Handle("/followups/due", http.HandlerFunc(ApplicationHandler.FollowupDueHandler)).Methods("GET")

	applicationRoutes := router.PathPrefix("/applications").Subrouter()

	applicationRoutes.Handle("", http.HandlerFunc(ApplicationHandler.FetchApplicationHandler)).Methods("GET")
	applicationRoutes.Handle("", http.HandlerFunc(ApplicationHandler.AddNewApplicationHandler)).Methods("POST")
	applicationRoutes.Handle("/export", http.HandlerFunc(ApplicationHandler.ExportApplicationHandler)).Methods("GET")
	applicationRoutes.Handle("/{id:[0-9]+}", http.HandlerFunc(ApplicationHandler.UpdateApplicationHandler)).Methods("PUT")
	applicationRoutes.Handle("/{id:[0-9]+}", http.HandlerFunc(ApplicationHandler.DeleteApplicationHandler)).Methods("DELETE")
	applicationRoutes.Handle("/{id:[0-9]+}/followup-email", http.HandlerFunc(ApplicationHandler.FollowupEmailHandler)).Methods("GET")
	applicationRoutes.Handle("/{id:[0-9]+}/followup-sent", http.HandlerFunc(ApplicationHandler.FollowupSentHandler)).Methods("POST")
}

func registerInterviewRoutes(router *mux.Router, InterviewHandler *controller.InterviewHandler) {
	interviewRoutes := router.PathPrefix("/interview-preps").Subrouter()

	interviewRoutes.Handle("", http.HandlerFunc(InterviewHandler.FetchInterviewPrepHandler)).Methods("GET")
	interviewRoutes.Handle("/{id:[0-9]+}", http.HandlerFunc(InterviewHandler.GetInterviewPrepByidHandler)).Methods("GET")
	interviewRoutes.Handle("/{id:[0-9]+}", http.HandlerFunc(InterviewHandler.DeleteInterviewPrepHandler)).Methods("DELETE")
}

func registerDashboardRoutes(router *mux.Router, DashboardHandler *controller.DashboardHandler) {
	router.Handle("/dashboard", http.HandlerFunc(DashboardHandler.GetDashboardHandler)).Methods("GET")
}

// registerFrontend serves the built React app (frontend/dist), if present. Unknown paths get index.html,
// so page links like /jobs/12 work when opened directly.
func registerFrontend(router *mux.Router, staticDir string) {
	st, err := os.Stat(staticDir)
	if err != nil || !st.IsDir() {
		return
	}
	files := http.FileServer(http.Dir(staticDir))
	router.PathPrefix("/").Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		path := filepath.Join(staticDir, filepath.Clean(r.URL.Path))
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(staticDir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	}))
}
