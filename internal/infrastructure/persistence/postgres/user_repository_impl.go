// internal/infrastructure/persistence/postgres/user_repository_impl.go
package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"background-job-service/internal/domain/job/entity"
	"background-job-service/internal/domain/job/repository"
	"github.com/google/uuid"
)

type UserRepositoryImpl struct {
	db *sql.DB
}

func NewUserRepositoryImpl(db *sql.DB) repository.UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) Save(ctx context.Context, user *entity.User) error {
	query := `
		INSERT INTO users (id, username, email, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.ExecContext(ctx, query,
		user.ID(),
		user.Username(),
		user.Email(),
		string(user.Role()),
		user.IsActive(),
		user.CreatedAt(),
		user.UpdatedAt(),
	)

	return err
}

func (r *UserRepositoryImpl) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	query := `
		SELECT id, username, email, role, is_active, created_at, updated_at
		FROM users WHERE id = $1`

	var (
		userID                                  uuid.UUID
		username, email, roleStr                string
		isActive                                bool
		createdAt, updatedAt                    time.Time
	)

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&userID, &username, &email, &roleStr, &isActive, &createdAt, &updatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return r.buildUserEntity(userID, username, email, roleStr, isActive, createdAt, updatedAt)
}

func (r *UserRepositoryImpl) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	query := `
		SELECT id, username, email, role, is_active, created_at, updated_at
		FROM users WHERE username = $1`

	return r.scanUser(ctx, query, username)
}

func (r *UserRepositoryImpl) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	query := `
		SELECT id, username, email, role, is_active, created_at, updated_at
		FROM users WHERE email = $1`

	return r.scanUser(ctx, query, email)
}

func (r *UserRepositoryImpl) FindAll(ctx context.Context, limit, offset int) ([]*entity.User, error) {
	query := `
		SELECT id, username, email, role, is_active, created_at, updated_at
		FROM users ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	return r.scanUsers(ctx, query, limit, offset)
}

func (r *UserRepositoryImpl) FindByRole(ctx context.Context, role entity.Role, limit, offset int) ([]*entity.User, error) {
	query := `
		SELECT id, username, email, role, is_active, created_at, updated_at
		FROM users WHERE role = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	return r.scanUsers(ctx, query, string(role), limit, offset)
}

func (r *UserRepositoryImpl) FindActiveUsers(ctx context.Context) ([]*entity.User, error) {
	query := `
		SELECT id, username, email, role, is_active, created_at, updated_at
		FROM users WHERE is_active = true ORDER BY created_at DESC`

	return r.scanUsers(ctx, query)
}

func (r *UserRepositoryImpl) Update(ctx context.Context, user *entity.User) error {
	query := `
		UPDATE users 
		SET username = $2, email = $3, role = $4, is_active = $5, updated_at = $6
		WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query,
		user.ID(),
		user.Username(),
		user.Email(),
		string(user.Role()),
		user.IsActive(),
		user.UpdatedAt(),
	)

	return err
}

func (r *UserRepositoryImpl) UpdateRole(ctx context.Context, id uuid.UUID, role entity.Role) error {
	query := `UPDATE users SET role = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, string(role))
	return err
}

func (r *UserRepositoryImpl) UpdateActiveStatus(ctx context.Context, id uuid.UUID, isActive bool) error {
	query := `UPDATE users SET is_active = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id, isActive)
	return err
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

func (r *UserRepositoryImpl) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, username).Scan(&exists)
	return exists, err
}

func (r *UserRepositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, email).Scan(&exists)
	return exists, err
}

func (r *UserRepositoryImpl) ExistsByUsernameExcludingID(ctx context.Context, username string, excludeID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = $1 AND id != $2)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, username, excludeID).Scan(&exists)
	return exists, err
}

func (r *UserRepositoryImpl) ExistsByEmailExcludingID(ctx context.Context, email string, excludeID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND id != $2)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, email, excludeID).Scan(&exists)
	return exists, err
}

func (r *UserRepositoryImpl) Count(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM users`
	var count int
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (r *UserRepositoryImpl) CountByRole(ctx context.Context, role entity.Role) (int, error) {
	query := `SELECT COUNT(*) FROM users WHERE role = $1`
	var count int
	err := r.db.QueryRowContext(ctx, query, string(role)).Scan(&count)
	return count, err
}

func (r *UserRepositoryImpl) CountActive(ctx context.Context) (int, error) {
	query := `SELECT COUNT(*) FROM users WHERE is_active = true`
	var count int
	err := r.db.QueryRowContext(ctx, query).Scan(&count)
	return count, err
}

func (r *UserRepositoryImpl) scanUser(ctx context.Context, query string, args ...interface{}) (*entity.User, error) {
	var (
		userID                                  uuid.UUID
		username, email, roleStr                string
		isActive                                bool
		createdAt, updatedAt                    time.Time
	)

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&userID, &username, &email, &roleStr, &isActive, &createdAt, &updatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, err
	}

	return r.buildUserEntity(userID, username, email, roleStr, isActive, createdAt, updatedAt)
}

func (r *UserRepositoryImpl) scanUsers(ctx context.Context, query string, args ...interface{}) ([]*entity.User, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*entity.User

	for rows.Next() {
		var (
			userID                                  uuid.UUID
			username, email, roleStr                string
			isActive                                bool
			createdAt, updatedAt                    time.Time
		)

		err := rows.Scan(
			&userID, &username, &email, &roleStr, &isActive, &createdAt, &updatedAt,
		)
		if err != nil {
			return nil, err
		}

		user, err := r.buildUserEntity(userID, username, email, roleStr, isActive, createdAt, updatedAt)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, rows.Err()
}

func (r *UserRepositoryImpl) buildUserEntity(
	userID uuid.UUID, username, email, roleStr string, isActive bool, createdAt, updatedAt time.Time,
) (*entity.User, error) {
	role := entity.Role(roleStr)
	
	return entity.ReconstructUser(userID, username, email, role, isActive, createdAt, updatedAt)
}