package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bhaskarchand/user-api/db/sqlc"
	"github.com/bhaskarchand/user-api/internal/models"
	"github.com/bhaskarchand/user-api/internal/repository"
	"go.uber.org/zap"
)

type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUserById(ctx context.Context, id int32) (models.UserResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
	GetUsers(ctx context.Context) ([]models.UserResponse, error)
	GetUsersPaginated(ctx context.Context, p models.PaginationParams) ([]models.UserResponse, int64, error)
}

type userService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

func NewUserService(repo repository.UserRepository, logger *zap.Logger) UserService {
	return &userService{repo: repo, logger: logger}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid dob format: %w", err)
	}
	if !dob.Before(time.Now()) {
		return models.UserResponse{}, fmt.Errorf("dob must be a date in the past")
	}

	params := sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	}

	user, err := s.repo.CreateUser(ctx, params)
	if err != nil {
		s.logger.Error("repository.CreateUser failed", zap.Error(err))
		return models.UserResponse{}, fmt.Errorf("could not create user: %w", err)
	}

	s.logger.Info("user created", zap.Int32("id", user.ID), zap.String("name", user.Name))

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

func (s *userService) GetUserById(ctx context.Context, id int32) (models.UserResponse, error) {
	user, err := s.repo.GetUserById(ctx, id)
	if err != nil {
		s.logger.Error("repository.GetUserById failed", zap.Error(err))
		return models.UserResponse{}, fmt.Errorf("could not get user: %w", err)
	}

	s.logger.Info("user retrieved", zap.Int32("id", user.ID), zap.String("name", user.Name))

	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
		Age:  calculateAge(user.Dob),
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse("2006-01-02", req.Dob)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid dob format: %w", err)
	}
	if !dob.Before(time.Now()) {
		return models.UserResponse{}, fmt.Errorf("dob must be a date in the past")
	}

	params := sqlc.UpdateUserParams{
		Name: req.Name,
		Dob:  dob,
		ID:   id,
	}

	user, err := s.repo.UpdateUser(ctx, params)
	if err != nil {
		s.logger.Error("repository.UpdateUser failed", zap.Error(err))
		return models.UserResponse{}, fmt.Errorf("could not update user: %w", err)
	}

	s.logger.Info("user updated", zap.Int32("id", user.ID), zap.String("name", user.Name))

	return models.UserResponse{
		// ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format("2006-01-02"),
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	err := s.repo.DeleteUser(ctx, id)
	if err != nil {
		s.logger.Error("repository.DeleteUser failed", zap.Error(err))
		return fmt.Errorf("could not delete user: %w", err)
	}

	s.logger.Info("user deleted", zap.Int32("id", id))

	return nil
}

func (s *userService) GetUsers(ctx context.Context) ([]models.UserResponse, error) {
	users, err := s.repo.GetUsers(ctx)
	if err != nil {
		s.logger.Error("repository.GetUsers failed", zap.Error(err))
		return nil, fmt.Errorf("could not get users: %w", err)
	}

	s.logger.Info("users retrieved", zap.Int("count", len(users)))

	userList := make([]models.UserResponse, len(users))
	for i, user := range users {
		userList[i] = models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			Dob:  user.Dob.Format("2006-01-02"),
			Age:  calculateAge(user.Dob),
		}
	}

	return userList, nil
}

func (s *userService) GetUsersPaginated(ctx context.Context, p models.PaginationParams) ([]models.UserResponse, int64, error) {
	total, err := s.repo.CountUsers(ctx)
	if err != nil {
		s.logger.Error("repository.CountUsers failed", zap.Error(err))
		return nil, 0, fmt.Errorf("could not count users: %w", err)
	}

	users, err := s.repo.GetUsersPaginated(ctx, p)
	if err != nil {
		s.logger.Error("repository.GetUsersPaginated failed", zap.Error(err))
		return nil, 0, fmt.Errorf("could not get users: %w", err)
	}

	s.logger.Info("users paginated", zap.Int32("limit", p.Limit), zap.Int32("offset", p.Offset), zap.Int64("total", total))

	userList := make([]models.UserResponse, len(users))
	for i, user := range users {
		userList[i] = models.UserResponse{
			ID:   user.ID,
			Name: user.Name,
			Dob:  user.Dob.Format("2006-01-02"),
			Age:  calculateAge(user.Dob),
		}
	}

	return userList, total, nil
}

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()
	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age
}
