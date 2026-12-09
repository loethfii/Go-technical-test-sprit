package services

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/repositories"
)

type AuthConfig struct {
	Secret []byte
	TTL    time.Duration
	Issuer string
}

func LoadAuthConfig() (AuthConfig, error) {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return AuthConfig{}, fmt.Errorf("JWT_SECRET must contain at least 32 bytes")
	}
	minutes := 60
	if value := os.Getenv("JWT_TTL_MINUTES"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 10080 {
			return AuthConfig{}, fmt.Errorf("JWT_TTL_MINUTES must be between 1 and 10080")
		}
		minutes = n
	}
	return AuthConfig{[]byte(secret), time.Duration(minutes) * time.Minute, "meeting-room-booking"}, nil
}

type AuthService struct {
	Repo    *repositories.References
	Config  AuthConfig
	MeCache *repositories.AuthMeCache
}
type AuthResult struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   int       `json:"expires_in"`
	User        *ent.User `json:"user"`
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}
func (s *AuthService) Register(ctx context.Context, name, email, password string) (*AuthResult, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 150 {
		return nil, dto.BadRequest("full_name must contain 1 to 150 characters")
	}
	normalized, err := dto.NormalizeEmail(email)
	if err != nil {
		return nil, dto.BadRequest(err.Error())
	}
	if err := dto.ValidatePassword(password); err != nil {
		return nil, dto.BadRequest(err.Error())
	}
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	account, err := s.Repo.Register(ctx, name, normalized, hash)
	if err != nil {
		return nil, err
	}
	return s.issue(account)
}

// A fixed valid bcrypt hash keeps unknown accounts on the password verification path too.
const dummyHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func (s *AuthService) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	normalized, err := dto.NormalizeEmail(email)
	if err != nil {
		return nil, dto.Unauthorized()
	}
	account, err := s.Repo.UserByEmail(ctx, normalized)
	if err != nil {
		if ent.IsNotFound(err) {
			_ = bcrypt.CompareHashAndPassword([]byte(dummyHash), []byte(password))
			return nil, dto.Unauthorized()
		}
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(password)) != nil || !account.IsActive {
		return nil, dto.Unauthorized()
	}
	return s.issue(account)
}
func (s *AuthService) issue(account *ent.User) (*AuthResult, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{Subject: account.ID.String(), Issuer: s.Config.Issuer, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(s.Config.TTL))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Config.Secret)
	if err != nil {
		return nil, err
	}
	return &AuthResult{token, "Bearer", int(s.Config.TTL.Seconds()), account}, nil
}
func (s *AuthService) ParseToken(raw string) (uuid.UUID, error) {
	id, _, err := s.ParseSession(raw)
	return id, err
}
func (s *AuthService) ParseSession(raw string) (uuid.UUID, time.Time, error) {
	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) { return s.Config.Secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithIssuer(s.Config.Issuer))
	if err != nil || !token.Valid {
		return uuid.Nil, time.Time{}, dto.Unauthorized()
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, time.Time{}, dto.Unauthorized()
	}
	return id, claims.ExpiresAt.Time, nil
}
func (s *AuthService) AuthenticateSession(ctx context.Context, raw string) (*ent.User, time.Time, error) {
	id, expires, err := s.ParseSession(raw)
	if err != nil {
		return nil, time.Time{}, err
	}
	account, err := s.Repo.User(ctx, id)
	if ent.IsNotFound(err) {
		return nil, time.Time{}, dto.Unauthorized()
	}
	return account, expires, err
}
func (s *AuthService) Authenticate(ctx context.Context, raw string) (*ent.User, error) {
	account, _, err := s.AuthenticateSession(ctx, raw)
	return account, err
}
