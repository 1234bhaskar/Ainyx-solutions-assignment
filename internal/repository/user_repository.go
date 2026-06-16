package repository

import (
	"context"

	"github.com/bhaskarchand/user-api/db/sqlc"
	"github.com/bhaskarchand/user-api/internal/models"
)

// UserRepository defines the contract for user persistence operations.
type UserRepository interface {
	CreateUser(ctx context.Context, params sqlc.CreateUserParams) (sqlc.User, error)
	GetUserById(ctx context.Context, id int32) (sqlc.User, error)
	UpdateUser(ctx context.Context, arg sqlc.UpdateUserParams) (sqlc.User, error)
	DeleteUser(ctx context.Context, id int32) error
	GetUsers(ctx context.Context) ([]sqlc.User, error)
	GetUsersPaginated(ctx context.Context, p models.PaginationParams) ([]sqlc.User, error)
	CountUsers(ctx context.Context) (int64, error)
}

type userRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(queries *sqlc.Queries) UserRepository {
	return &userRepository{queries: queries}
}

func (r *userRepository) CreateUser(ctx context.Context, params sqlc.CreateUserParams) (sqlc.User, error) {
	return r.queries.CreateUser(ctx, params)
}

func (r *userRepository) GetUserById(ctx context.Context, id int32) (sqlc.User, error) {
	return r.queries.GetUserById(ctx, id)
}

func (r *userRepository) UpdateUser(ctx context.Context, arg sqlc.UpdateUserParams) (sqlc.User, error) {
	return r.queries.UpdateUser(ctx, arg)
}

func (r *userRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

func (r *userRepository) GetUsers(ctx context.Context) ([]sqlc.User, error) {
	return r.queries.GetUsers(ctx)
}

func (r *userRepository) GetUsersPaginated(ctx context.Context, p models.PaginationParams) ([]sqlc.User, error) {
	return r.queries.GetUsersPaginated(ctx, sqlc.GetUsersPaginatedParams{
		Limit:  p.Limit,
		Offset: p.Offset,
	})
}

func (r *userRepository) CountUsers(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}
