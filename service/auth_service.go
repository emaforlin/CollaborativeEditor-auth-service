package service

import (
	"fmt"
	"time"

	"github.com/emaforlin/ce-auth-service/repository"
	"github.com/emaforlin/ce-auth-service/utils"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo repository.UserRepository
}

func NewAuthService(repo repository.UserRepository) *AuthService {
	return &AuthService{repo: repo}
}

func (a *AuthService) LoginUser(loginData LoginUserDto) (string, error) {
	user, err := a.repo.GetUserByEmail(loginData.Email)
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(loginData.Password)); err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	token, err := createJWT(user.ID)
	if err != nil {
		return "", fmt.Errorf("failed to create token")
	}
	return token, nil
}

// createJWT generates a signed JWT token for the authenticated user using HS256.
// Env vars:
// - JWT_SECRET: HMAC secret to sign the token (default: "dev-secret-change-me")
// - JWT_EXPIRES_IN_MINUTES: token TTL in minutes (default: 60)
func createJWT(userID string) (string, error) {
	secret := utils.GetEnvOrDefault("JWT_SECRET", "dev-secret-change-me")
	expMinutesStr := utils.GetEnvOrDefault("JWT_EXPIRES_IN_MINUTES", "60")

	// parse TTL
	ttlMinutes := 60
	if d, err := time.ParseDuration(expMinutesStr + "m"); err == nil {
		ttlMinutes = int(d.Minutes())
	}

	now := time.Now().UTC()
	claims := jwt.MapClaims{
		"sub": userID,
		"iat": now.Unix(),
		"exp": now.Add(time.Duration(ttlMinutes) * time.Minute).Unix(),
		"iss": "ce-auth-service",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return signed, nil
}
