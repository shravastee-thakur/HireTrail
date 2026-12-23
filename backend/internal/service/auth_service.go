package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/shravastee-thakur/hireTrail/backend/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo      *repository.UserRepository
	jwtManager    *JWTManager
	refreshExpiry time.Duration
}

func NewAuthService(userRepo *repository.UserRepository, jwtManager *JWTManager) *AuthService {
	return &AuthService{
		userRepo:      userRepo,
		jwtManager:    jwtManager,
		refreshExpiry: 7 * 24 * time.Hour,
	}
}

func generateRandomToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (accessToken string, refreshToken string, err error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}
	if user == nil {
		return "", "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", errors.New("invalid credentials")
	}

	accessToken, err = s.jwtManager.GenerateAccessToken(user.ID)
	if err != nil {
		return "", "", errors.New("failed to generate access token")
	}

	refreshToken, err = generateRandomToken()
	if err != nil {
		return "", "", errors.New("failed to generate refresh token")
	}

	tokenHash := repository.HashToken(refreshToken)
	expiresAt := time.Now().Add(s.refreshExpiry)

	if err := s.userRepo.UpdateRefreshToken(ctx, user.ID, tokenHash, expiresAt); err != nil {
		return "", "", errors.New("failed to store refresh token")
	}

	return accessToken, refreshToken, nil
}
