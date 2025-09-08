package repository


import (
	"background-job-service/internal/domain/job/entity"
	"context"

	"github.com/google/uuid"
)

type UserRepository interface {
	Save(ctx context.Context, user *entity.User) error

	FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error)
	FindByUsername(ctx context.Context, username string)(*entity.User ,error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error)
	FindAll(ctx context.Context, limit, offset int) ([]*entity.User, error)
	FindByRole(ctx context.Context, role entity.Role, limit, offset int) ([]*entity.User, error)
	FindActiveUsers(ctx context.Context) ([]*entity.User, error)

	Update(ctx context.Context, user *entity.User) error
	UpdateRole(ctx context.Context, id uuid.UUID, role entity.Role) error
	UpdateActiveStatus(ctx context.Context, id uuid.UUID, isActive bool) error
	
	// Delete operations
	Delete(ctx context.Context, id uuid.UUID) error
	
	// Validation operations
	ExistsByUsername(ctx context.Context, username string) (bool, error)
	// ExistsByEmail(ctx context.Context, email string) (bool, error)
	// ExistsByUsernameExcludingID(ctx context.Context, username string, excludeID uuid.UUID) (bool, error)
	

	Count(ctx context.Context) (int, error)
}