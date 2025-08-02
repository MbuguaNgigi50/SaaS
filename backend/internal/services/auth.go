// internal/services/auth.go
package services

import (
	"context"
	"fmt"
	"time"

	"github.com/MbuguaNgigi50/Teampulse2.0/internal/config"
	"github.com/MbuguaNgigi50/Teampulse2.0/internal/models"
	"github.com/MbuguaNgigi50/Teampulse2.0/internal/repositories"
	"github.com/MbuguaNgigi50/Teampulse2.0/internal/utils"

	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

type AuthService struct {
	userRepo    repositories.UserRepository
	redisClient *redis.Client
	config      *config.Config
}

func NewAuthService(userRepo repositories.UserRepository, redisClient *redis.Client, config *config.Config) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		redisClient: redisClient,
		config:      config,
	}
}

func (s *AuthService) Register(ctx context.Context, req *models.UserRegistrationRequest) (*models.AuthResponse, error) {
	// Check if user already exists
	existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Create new user
	user := &models.User{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Password:  req.Password,
		IsActive:  true,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate tokens
	accessToken, err := utils.GenerateToken(user.ID, user.TenantID, user.Email, s.config.JWTSecret, s.config.JWTExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := utils.GenerateToken(user.ID, user.TenantID, user.Email, s.config.JWTSecret, s.config.RefreshExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store session in Redis
	sessionKey := fmt.Sprintf("session:%s", user.ID.String())
	sessionData := map[string]interface{}{
		"user_id":       user.ID.String(),
		"tenant_id":     user.TenantID.String(),
		"email":         user.Email,
		"refresh_token": refreshToken,
		"created_at":    time.Now().Unix(),
	}

	if err := s.redisClient.HMSet(ctx, sessionKey, sessionData).Err(); err != nil {
		return nil, fmt.Errorf("failed to store session: %w", err)
	}

	if err := s.redisClient.Expire(ctx, sessionKey, s.config.RefreshExpiry).Err(); err != nil {
		return nil, fmt.Errorf("failed to set session expiry: %w", err)
	}

	// Clear password before returning
	user.Password = ""

	return &models.AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.JWTExpiry.Seconds()),
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req *models.UserLoginRequest) (*models.AuthResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Verify password
	if !utils.CheckPasswordHash(req.Password, user.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Update last login
	if err := s.userRepo.UpdateLastLogin(ctx, user.ID); err != nil {
		// Log error but don't fail the login
		fmt.Printf("Failed to update last login for user %s: %v\n", user.ID, err)
	}

	// Generate tokens
	accessToken, err := utils.GenerateToken(user.ID, user.TenantID, user.Email, s.config.JWTSecret, s.config.JWTExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := utils.GenerateToken(user.ID, user.TenantID, user.Email, s.config.JWTSecret, s.config.RefreshExpiry)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store session in Redis
	sessionKey := fmt.Sprintf("session:%s", user.ID.String())
	sessionData := map[string]interface{}{
		"user_id":       user.ID.String(),
		"tenant_id":     user.TenantID.String(),
		"email":         user.Email,
		"refresh_token": refreshToken,
		"created_at":    time.Now().Unix(),
	}

	if err := s.redisClient.HMSet(ctx, sessionKey, sessionData).Err(); err != nil {
		return nil, fmt.Errorf("failed to store session: %w", err)
	}

	if err := s.redisClient.Expire(ctx, sessionKey, s.config.RefreshExpiry).Err(); err != nil {
		return nil, fmt.Errorf("failed to set session expiry: %w", err)
	}

	// Clear password before returning
	user.Password = ""

	return &models.AuthResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.config.JWTExpiry.Seconds()),
	}, nil
}

func (s *AuthService) Logout(ctx context.Context, userID uuid.UUID) error {
	sessionKey := fmt.Sprintf("session:%s", userID.String())
	return s.redisClient.Del(ctx, sessionKey).Err()
}
