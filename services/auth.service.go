package services

import (
	"backend-service/configs"
	"backend-service/dto"
	"backend-service/models"
	repository "backend-service/repositories"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	Config         *configs.Config
	DB             *gorm.DB
	UserRepository repository.UserRepository
}

func NewAuthService(DB *gorm.DB, config *configs.Config) AuthService {
	return AuthService{
		Config:         config,
		DB:             DB,
		UserRepository: repository.NewUserRepository(DB),
	}
}

func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func (s *AuthService) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func (s *AuthService) GenerateJWT(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // 1 day expiry
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.Config.JWTSecret))
}

func (s *AuthService) Signup(name, email, password string) (*models.PlatformUser, error) {
	// check if user already exists
	_, err := s.UserRepository.FindByEmail(email)
	if err == nil {
		return nil, errors.New("user already exists")
	}

	hashedPassword, err := s.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &models.PlatformUser{
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}

	if err := s.UserRepository.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(email, password string) (dto.LoginResponse, error) {
	user, err := s.UserRepository.FindByEmail(email)
	if err != nil {
		return dto.LoginResponse{}, errors.New("invalid email or password")
	}

	if !s.CheckPasswordHash(password, user.Password) {
		return dto.LoginResponse{}, errors.New("invalid email or password")
	}

	token, err := s.GenerateJWT(user.ID)
	if err != nil {
		return dto.LoginResponse{}, err
	}

	return dto.LoginResponse{
		Token: token,
		User: dto.UserResponse{
			Name:  user.Name,
			Email: user.Email,
		},
	}, nil
}
