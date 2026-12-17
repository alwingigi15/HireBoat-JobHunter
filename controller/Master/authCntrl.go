package controller

import (
	"errors"
	"net/http"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
	mservice "hireboat/service"
	"hireboat/utils"
)

// AuthHandler serves register, login, logout and "who am I".
type AuthHandler struct {
}

// RegisterHandler: POST /api/auth/register – {"name", "email", "password"}. Creates the account and logs in.
func (h *AuthHandler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	objReq := models.RegisterRequest{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	AuthService := mservice.AuthServiceInterface(&mservice.AuthService{})
	user, token, err := AuthService.Register(&objReq)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, mrepo.ErrEmailTaken) {
			status = http.StatusConflict
		}
		utils.HandleError(w, err, "", status)
		return
	}
	utils.SetSessionCookie(w, token, int(mservice.SessionDuration.Seconds()))
	utils.SuccessResponse(w, "Account created successfully", user, http.StatusCreated)
}

// LoginHandler: POST /api/auth/login – {"email", "password"}.
func (h *AuthHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	objReq := models.LoginRequest{}
	if err := utils.DecodeBody(r, &objReq); err != nil {
		utils.HandleError(w, err, "Failed to decode request body", http.StatusBadRequest)
		return
	}

	AuthService := mservice.AuthServiceInterface(&mservice.AuthService{})
	user, token, err := AuthService.Login(&objReq)
	if err != nil {
		if errors.Is(err, mservice.ErrInvalidLogin) {
			utils.HandleError(w, nil, err.Error(), http.StatusUnauthorized)
		} else {
			utils.HandleError(w, err, "", http.StatusBadRequest)
		}
		return
	}
	utils.SetSessionCookie(w, token, int(mservice.SessionDuration.Seconds()))
	utils.SuccessResponse(w, "Logged in successfully", user, http.StatusOK)
}

// LogoutHandler: POST /api/auth/logout
func (h *AuthHandler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(utils.SessionCookie); err == nil {
		AuthService := mservice.AuthServiceInterface(&mservice.AuthService{})
		AuthService.Logout(cookie.Value)
	}
	utils.SetSessionCookie(w, "", -1)
	utils.SuccessResponse(w, "Logged out", nil, http.StatusOK)
}

// CurrentUserHandler: GET /api/auth/user – the logged-in account (401 when logged out).
func (h *AuthHandler) CurrentUserHandler(w http.ResponseWriter, r *http.Request) {
	UserRepo := mrepo.UserRepositoryInterface(&mrepo.UserRepository{})
	user, err := UserRepo.GetUserByid(utils.GetUserId(r))
	if err != nil {
		utils.HandleError(w, err, "please log in", http.StatusUnauthorized)
		return
	}
	utils.SuccessResponse(w, "User fetched successfully", user, http.StatusOK)
}
