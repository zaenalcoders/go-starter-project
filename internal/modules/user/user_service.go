package user

import (
	"errors"

	"github.com/hibiken/asynq"
	"go-crud-app/internal/pkg/hash"
	"go-crud-app/internal/queue"
	"gorm.io/gorm"
)

type UserService struct {
	Repo  *UserRepository
	Queue *asynq.Client
}

func NewUserService(repo *UserRepository, q *asynq.Client) *UserService {
	return &UserService{Repo: repo, Queue: q}
}

func (s *UserService) Create(req CreateUserRequest) (*User, error) {
	if _, err := s.Repo.FindByEmail(req.Email); !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("email already exists")
	}
	pw, err := hash.Make(req.Password)
	if err != nil {
		return nil, err
	}
	role := req.Role
	if role == "" {
		role = "user"
	}
	u := &User{Name: req.Name, Email: req.Email, Password: pw, Role: role}
	if err := s.Repo.Create(u); err != nil {
		return nil, err
	}
	if s.Queue != nil {
		if task, err := queue.NewWelcomeEmailTask(u.Name, u.Email); err == nil {
			_, _ = s.Queue.Enqueue(task)
		}
	}
	return u, nil
}

func (s *UserService) FindAll(limit int, pointer uint, search string) ([]User, *uint, error) {
	return s.Repo.Search(limit, pointer, search)
}

func (s *UserService) FindByID(id uint) (*User, error) {
	return s.Repo.FindByID(id)
}

func (s *UserService) Update(id uint, req UpdateUserRequest) (*User, error) {
	u, err := s.Repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != "" {
		u.Name = req.Name
	}
	if req.Email != "" {
		u.Email = req.Email
	}
	if req.Role != "" {
		u.Role = req.Role
	}
	return u, s.Repo.Update(u)
}

func (s *UserService) Delete(id uint) error {
	u, err := s.Repo.FindByID(id)
	if err != nil {
		return err
	}
	return s.Repo.Delete(u)
}
