package user

import (
	"context"

	domainUser "github.com/tomygp97/invexa/internal/domain/user"
)

type PasswordHasher interface {
	HashPassword(password string) (string, error)
}

type Service struct {
	userRepo       UserRepository
	passwordHasher PasswordHasher
}

func NewService(userRepo UserRepository, passwordHasher PasswordHasher) *Service {
	return &Service{userRepo: userRepo, passwordHasher: passwordHasher}
}

func (s *Service) GetUsers(ctx context.Context) ([]domainUser.User, error) {
	return s.userRepo.GetUsers(ctx)
}

func (s *Service) GetUserByID(ctx context.Context, id string) (*domainUser.User, error) {
	if id == "" {
		return nil, domainUser.ErrInvalidID
	}
	return s.userRepo.GetUserByID(ctx, id)
}

func (s *Service) CreateUser(ctx context.Context, username, email, password string, role domainUser.UserRole) (*domainUser.User, error) {
	u, err := domainUser.NewUser(username, email, password, role)
	if err != nil {
		return nil, err
	}

	u.Password, err = s.passwordHasher.HashPassword(u.Password)
	if err != nil {
		return nil, err
	}

	return u, s.userRepo.CreateUser(ctx, u)
}

func (s *Service) UpdateUser(ctx context.Context, id string, username, email string, role domainUser.UserRole) (*domainUser.User, error) {
	if id == "" {
		return nil, domainUser.ErrInvalidID
	}
	user, err := s.userRepo.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := user.Update(username, email, role); err != nil {
		return nil, err
	}
	return user, s.userRepo.UpdateUser(ctx, user)
}

func (s *Service) DeleteUser(ctx context.Context, id string) (deleted bool, err error) {
	if id == "" {
		return false, domainUser.ErrInvalidID
	}
	return s.userRepo.DeleteUser(ctx, id)
}
