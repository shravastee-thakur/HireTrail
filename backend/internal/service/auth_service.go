package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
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

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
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

	tokenHash := hashToken(refreshToken)
	expiresAt := time.Now().Add(s.refreshExpiry)

	if err := s.userRepo.UpdateRefreshToken(ctx, user.ID, tokenHash, expiresAt); err != nil {
		return "", "", errors.New("failed to store refresh token")
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (string, error) {
	tokenHash := hashToken(refreshToken)

	user, err := s.userRepo.GetByRefreshTokenHash(ctx, tokenHash)
	if err != nil || user == nil {
		return "", errors.New("invalid refresh token")
	}

	if user.RefreshTokenExpiresAt == nil || time.Now().After(*user.RefreshTokenExpiresAt) {
		return "", errors.New("refresh token expired")
	}

	accessToken, err := s.jwtManager.GenerateAccessToken(user.ID)
	if err != nil {
		return "", errors.New("failed to generate access token")
	}

	return accessToken, nil
}

func (s *AuthService) Logout(ctx context.Context, userID string, refreshToken string) error {
	tokenHash := hashToken(refreshToken)

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return errors.New("user not found")
	}

	if user.RefreshToken == nil || *user.RefreshToken != tokenHash {
		return errors.New("invalid refresh token")
	}

	return s.userRepo.ClearRefreshToken(ctx, userID)
}
