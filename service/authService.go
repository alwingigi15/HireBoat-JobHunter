package service

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"hireboat/models"
	mrepo "hireboat/repo/masters"
)

type AuthServiceInterface interface {
	Register(req *models.RegisterRequest) (*models.User, string, error)
	Login(req *models.LoginRequest) (*models.User, string, error)
	Logout(token string) error
	UserIdFromToken(token string) (int64, error)
}

// AuthService handles accounts: register, login (password check), sessions and logout.
type AuthService struct {
}

// SessionDuration is how long you stay logged in.
const SessionDuration = 30 * 24 * time.Hour

// ErrInvalidLogin is shown for a wrong email OR a wrong password (never say which one).
var ErrInvalidLogin = errors.New("invalid email or password")

// a valid bcrypt hash, used so that a login with an unknown email takes as long as one with a wrong password
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("hireboat-dummy-password"), bcrypt.DefaultCost)

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// Register checks the name, email and password, creates the account and logs it in.
func (s *AuthService) Register(req *models.RegisterRequest) (*models.User, string, error) {
	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)

	switch {
	case name == "":
		return nil, "", errors.New("name is required")
	case utf8.RuneCountInString(name) > 100:
		return nil, "", errors.New("name is too long (max 100 characters)")
	case email == "":
		return nil, "", errors.New("email is required")
	case len(email) > 254:
		return nil, "", errors.New("email is too long")
	case utf8.RuneCountInString(req.Password) < 8:
		return nil, "", errors.New("password must be at least 8 characters")
	case len(req.Password) > 72: // bcrypt only uses the first 72 bytes
		return nil, "", errors.New("password is too long (max 72 characters)")
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || !strings.Contains(email[strings.LastIndex(email, "@"):], ".") {
		return nil, "", errors.New("enter a valid email address")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}
	UserRepo := mrepo.UserRepositoryInterface(&mrepo.UserRepository{})
	user, err := UserRepo.AddNewUser(name, email, string(hash))
	if err != nil {
		return nil, "", err
	}
	token, err := s.newSession(user.Id)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

// Login checks the email and password and starts a new session.
func (s *AuthService) Login(req *models.LoginRequest) (*models.User, string, error) {
	email := normalizeEmail(req.Email)
	if email == "" || req.Password == "" {
		return nil, "", errors.New("enter your email and password")
	}
	UserRepo := mrepo.UserRepositoryInterface(&mrepo.UserRepository{})
	user, err := UserRepo.GetUserByEmail(email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			return nil, "", ErrInvalidLogin
		}
		return nil, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return nil, "", ErrInvalidLogin
	}
	token, err := s.newSession(user.Id)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

func (s *AuthService) Logout(token string) error {
	if token == "" {
		return nil
	}
	UserRepo := mrepo.UserRepositoryInterface(&mrepo.UserRepository{})
	return UserRepo.DeleteSession(hashToken(token))
}

// UserIdFromToken returns the user of a session cookie (error = not logged in).
func (s *AuthService) UserIdFromToken(token string) (int64, error) {
	if token == "" {
		return 0, errors.New("not logged in")
	}
	UserRepo := mrepo.UserRepositoryInterface(&mrepo.UserRepository{})
	return UserRepo.GetUserIdBySession(hashToken(token))
}

// newSession makes a random 256-bit token (sent to the browser as a cookie) and stores its hash.
func (s *AuthService) newSession(userId int64) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	UserRepo := mrepo.UserRepositoryInterface(&mrepo.UserRepository{})
	if err := UserRepo.AddNewSession(userId, hashToken(token), time.Now().Add(SessionDuration)); err != nil {
		return "", err
	}
	return token, nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
