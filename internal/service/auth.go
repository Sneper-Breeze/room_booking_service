package service

import (
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"room-booking/internal/model"
	"room-booking/internal/repository"
	"room-booking/pkg/jwt"
	passwordutil "room-booking/pkg/password"
)

var (
	ErrEmailExists      = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailRequired    = errors.New("email and password are required")
)

type AuthService struct {
	repo      *repository.UserRepository
	jwtSecret string
}

func NewAuthService(db *sqlx.DB, jwtSecret string) *AuthService {
	return &AuthService{
		repo:      repository.NewUserRepository(db),
		jwtSecret: jwtSecret,
	}
}

func (s *AuthService) Register(email, password, role string) (*model.User, error) {
	if email == "" || password == "" {
		return nil, ErrEmailRequired
	}

	// defaulting to user if not specified properly
	if role != "admin" && role != "user" {
		role = "user"
	}

	exists, _ := s.repo.EmailExists(email)
	if exists {
		return nil, ErrEmailExists
	}

	hashedPassword, err := passwordutil.HashPassword(password)
	if err != nil {
		return nil, err
	}

	userID := uuid.New()
	user := &model.User{
		ID:           userID,
		Email:        email,
		PasswordHash: &hashedPassword,
		Role:         role,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	if email == "" || password == "" {
		return "", ErrEmailRequired
	}

	user, err := s.repo.GetByEmail(email)
	if err != nil {
		return "", ErrInvalidCredentials
	}

	if user.PasswordHash == nil {
		return "", ErrInvalidCredentials
	}

	if !passwordutil.CheckPassword(password, *user.PasswordHash) {
		return "", ErrInvalidCredentials
	}

	return jwt.GenerateToken(user.ID, user.Role, s.jwtSecret)
}

func (s *AuthService) DummyLogin(role string) (string, error) {
	if role != "admin" && role != "user" {
		return "", errors.New("invalid role")
	}

	var userID uuid.UUID
	if role == "admin" {
		userID = AdminUserID
	} else {
		userID = UserUserID
	}

	return jwt.GenerateToken(userID, role, s.jwtSecret)
}

var (
	AdminUserID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
	UserUserID  = uuid.MustParse("00000000-0000-0000-0000-000000000002")
)
