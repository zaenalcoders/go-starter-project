package auth

import (
	"errors"

	"go-crud-app/config"
	"go-crud-app/internal/modules/user"
	"go-crud-app/internal/pkg/hash"
	jwtutil "go-crud-app/internal/pkg/jwt"
)

type AuthService struct {
	UserRepo *user.UserRepository
	Config   config.Config
}

func NewAuthService(repo *user.UserRepository, cfg config.Config) *AuthService {
	return &AuthService{UserRepo: repo, Config: cfg}
}

func (s *AuthService) Login(req LoginRequest) (string, *user.User, error) {
	u, err := s.UserRepo.FindByEmail(req.Email)
	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}
	if !hash.Check(u.Password, req.Password) {
		return "", nil, errors.New("invalid credentials")
	}
	token, err := jwtutil.Generate(u.ID, u.Role, s.Config.JWTSecret, s.Config.JWTExpiresIn)
	return token, u, err
}
