package mysql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	domainUser "github.com/tomygp97/invexa/internal/domain/user"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUsers(ctx context.Context) ([]domainUser.User, error) {
	q := `SELECT * FROM users WHERE deleted_at IS NULL ORDER BY created_at DESC`

	users := []domainUser.User{}
	err := r.db.SelectContext(ctx, &users, q)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*domainUser.User, error) {
	q := `SELECT * FROM users WHERE id = ? AND deleted_at IS NULL`
	var user domainUser.User
	err := r.db.GetContext(ctx, &user, q, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domainUser.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, user *domainUser.User) error {
	q := `INSERT INTO users (id, username, email, password, role) VALUES (?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, q, user.ID, user.Username, user.Email, user.Password, user.Role)
	if err != nil {
		if IsDuplicateEntry(err) {
			return domainUser.ErrEmailAlreadyExists
		}
		return err
	}
	return nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user *domainUser.User) error {
	q := `UPDATE users SET username = ?, email = ?, password = ?, role = ? WHERE id = ? AND deleted_at IS NULL`
	result, err := r.db.ExecContext(ctx, q, user.Username, user.Email, user.Password, user.Role, user.ID)
	if err != nil {
		if IsDuplicateEntry(err) {
			return domainUser.ErrEmailAlreadyExists
		}
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domainUser.ErrNotFound
	}
	return nil
}

func (r *UserRepository) DeleteUser(ctx context.Context, id string) (deleted bool, err error) {
	q := `UPDATE users SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`
	result, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return false, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if rowsAffected == 0 {
		return false, domainUser.ErrNotFound
	}
	return true, nil
}
