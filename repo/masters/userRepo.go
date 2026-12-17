package repo

import (
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"hireboat/config"
	"hireboat/models"
)

// ErrEmailTaken is returned when someone registers with an email that already has an account.
var ErrEmailTaken = errors.New("an account with this email already exists")

type UserRepositoryInterface interface {
	AddNewUser(name, email, passwordHash string) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	GetUserByid(id int64) (*models.User, error)
	AddNewSession(userId int64, tokenHash string, expiresAt time.Time) error
	GetUserIdBySession(tokenHash string) (int64, error)
	DeleteSession(tokenHash string) error
}

type UserRepository struct {
}

// AddNewUser creates the account and its (empty) settings row in one transaction.
// The settings start with your name and email, so emails you write in HireBoat are signed correctly.
func (r *UserRepository) AddNewUser(name, email, passwordHash string) (*models.User, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	tx, err := myDb.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	user := models.User{Name: name, Email: email}
	query := `INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING id, ` + ts("created_at")
	if err := tx.QueryRow(query, name, email, passwordHash).Scan(&user.Id, &user.CreatedAt); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation on users.email
			return nil, ErrEmailTaken
		}
		log.Println("Error inserting user:", err)
		return nil, err
	}
	if _, err := tx.Exec(`INSERT INTO user_settings (user_id, full_name, email) VALUES ($1, $2, $3)`, user.Id, name, email); err != nil {
		log.Println("Error inserting user settings:", err)
		return nil, err
	}
	return &user, tx.Commit()
}

func (r *UserRepository) GetUserByEmail(email string) (*models.User, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	var u models.User
	query := `SELECT id, name, email, password_hash, ` + ts("created_at") + ` FROM users WHERE email = $1`
	if err := myDb.QueryRow(query, email).Scan(&u.Id, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) GetUserByid(id int64) (*models.User, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return nil, err
	}
	var u models.User
	query := `SELECT id, name, email, ` + ts("created_at") + ` FROM users WHERE id = $1`
	if err := myDb.QueryRow(query, id).Scan(&u.Id, &u.Name, &u.Email, &u.CreatedAt); err != nil {
		return nil, err
	}
	return &u, nil
}

// AddNewSession saves a login. Only the SHA-256 of the cookie token is stored, never the token itself.
func (r *UserRepository) AddNewSession(userId int64, tokenHash string, expiresAt time.Time) error {
	myDb, err := config.DbConnection()
	if err != nil {
		log.Println("Database Connection Error:", err)
		return err
	}
	_, err = myDb.Exec(`INSERT INTO user_sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`, tokenHash, userId, expiresAt.UTC())
	if err != nil {
		log.Println("Error inserting session:", err)
	}
	return err
}

// GetUserIdBySession returns the logged-in user of a (not expired) session.
func (r *UserRepository) GetUserIdBySession(tokenHash string) (int64, error) {
	myDb, err := config.DbConnection()
	if err != nil {
		return 0, err
	}
	var userId int64
	err = myDb.QueryRow(`SELECT user_id FROM user_sessions WHERE token_hash = $1 AND expires_at > (now() AT TIME ZONE 'utc')`, tokenHash).Scan(&userId)
	return userId, err
}

func (r *UserRepository) DeleteSession(tokenHash string) error {
	myDb, err := config.DbConnection()
	if err != nil {
		return err
	}
	_, err = myDb.Exec(`DELETE FROM user_sessions WHERE token_hash = $1`, tokenHash)
	return err
}
