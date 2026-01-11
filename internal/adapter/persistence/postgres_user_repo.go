package persistence

import (
	"context"
	"errors"

	"crud-user/internal/domain/user"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepository struct {
	db *pgxpool.Pool
}

func NewPostgresUserRepository(db *pgxpool.Pool) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

// Create User
func (r *PostgresUserRepository) Create(u *user.User) error {
	_, err := r.db.Exec(context.Background(),
		`INSERT INTO users (name, email, password, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		u.Name, u.Email, u.Password, u.CreatedAt, u.UpdatedAt,
	)
	return err
}

// Update User
func (r *PostgresUserRepository) Update(u *user.User) error {
	cmd, err := r.db.Exec(context.Background(),
		`UPDATE users SET name=$1, email=$2, updated_at=$3
		 WHERE id=$4`,
		u.Name, u.Email, u.UpdatedAt, u.ID,
	)

	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("user not found")
	}
	return nil
}

// Delete User
func (r *PostgresUserRepository) Delete(id int64) error {
	cmd, err := r.db.Exec(context.Background(),
		`DELETE FROM users WHERE id=$1`, id)

	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return errors.New("user not found")
	}
	return nil
}

// Get By ID
func (r *PostgresUserRepository) GetByID(id int64) (*user.User, error) {
	row := r.db.QueryRow(context.Background(),
		`SELECT id, name, email, created_at, updated_at
		 FROM users WHERE id=$1`, id)

	var u user.User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// List All
func (r *PostgresUserRepository) List() ([]user.User, error) {
	rows, err := r.db.Query(context.Background(),
		`SELECT id, name, email, created_at, updated_at
		 FROM users ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []user.User{}
	for rows.Next() {
		var u user.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
