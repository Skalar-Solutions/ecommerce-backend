package user

import (
	"database/sql"
	"errors"
)

var ErrNotFound = errors.New("user not found")

type Repository interface {
	FindByEmail(email string) (*User, error)
	Create(u *User) error
}

type postgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) FindByEmail(email string) (*User, error) {
	row := r.db.QueryRow(
		`SELECT id, email, google_id, role, created_at FROM users WHERE email = $1`,
		email,
	)
	var u User
	if err := row.Scan(&u.ID, &u.Email, &u.GoogleID, &u.Role, &u.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (r *postgresRepository) Create(u *User) error {
	return r.db.QueryRow(
		`INSERT INTO users (email, google_id, role) VALUES ($1, $2, $3) RETURNING id, created_at`,
		u.Email, u.GoogleID, u.Role,
	).Scan(&u.ID, &u.CreatedAt)
}