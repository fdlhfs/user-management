package service

import (
	"time"

	"crud-user/internal/domain/user"
	"crud-user/internal/usecase/command"
	"crud-user/internal/usecase/query"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo user.Repository
}

func NewUserService(r user.Repository) *UserService {
	return &UserService{repo: r}
}

// COMMANDS (Write)

func (s *UserService) Create(cmd command.CreateUserCommand) error {
	now := time.Now()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cmd.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	u := &user.User{
		Name:      cmd.Name,
		Email:     cmd.Email,
		Password:  string(hashedPassword),
		CreatedAt: now,
		UpdatedAt: now,
	}

	return s.repo.Create(u)
}

func (s *UserService) Update(cmd command.UpdateUserCommand) error {
	u := &user.User{
		ID:        cmd.ID,
		Name:      cmd.Name,
		Email:     cmd.Email,
		UpdatedAt: time.Now(),
	}

	return s.repo.Update(u)
}

func (s *UserService) Delete(cmd command.DeleteUserCommand) error {
	return s.repo.Delete(cmd.ID)
}

// QUERIES (Read)

func (s *UserService) Get(q query.GetUserQuery) (*user.User, error) {
	return s.repo.GetByID(q.ID)
}

func (s *UserService) List(q query.ListUserQuery) ([]user.User, error) {
	return s.repo.List()
}
