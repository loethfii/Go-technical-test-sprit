package services_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"user-management-go/ent"
	"user-management-go/services"
)

func TestJWTRejectsInvalidClaimsAndSignatures(t *testing.T) {
	config := services.AuthConfig{Secret: []byte("unit-test-secret-at-least-32-bytes-long"), TTL: time.Hour, Issuer: "test"}
	auth := &services.AuthService{Config: config}
	id := uuid.New()
	for _, tc := range []struct {
		name   string
		method jwt.SigningMethod
		secret any
		claims jwt.RegisteredClaims
		valid  bool
	}{
		{"valid", jwt.SigningMethodHS256, config.Secret, jwt.RegisteredClaims{Subject: id.String(), Issuer: "test", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, true},
		{"expired", jwt.SigningMethodHS256, config.Secret, jwt.RegisteredClaims{Subject: id.String(), Issuer: "test", ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour))}, false},
		{"missing expiry", jwt.SigningMethodHS256, config.Secret, jwt.RegisteredClaims{Subject: id.String(), Issuer: "test"}, false},
		{"wrong issuer", jwt.SigningMethodHS256, config.Secret, jwt.RegisteredClaims{Subject: id.String(), Issuer: "other", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, false},
		{"wrong secret", jwt.SigningMethodHS256, []byte("different-secret"), jwt.RegisteredClaims{Subject: id.String(), Issuer: "test", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, false},
		{"wrong algorithm", jwt.SigningMethodHS384, config.Secret, jwt.RegisteredClaims{Subject: id.String(), Issuer: "test", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, false},
		{"invalid subject", jwt.SigningMethodHS256, config.Secret, jwt.RegisteredClaims{Subject: "not-a-uuid", Issuer: "test", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour))}, false},
		{"future issued at", jwt.SigningMethodHS256, config.Secret, jwt.RegisteredClaims{Subject: id.String(), Issuer: "test", IssuedAt: jwt.NewNumericDate(time.Now().Add(time.Hour)), ExpiresAt: jwt.NewNumericDate(time.Now().Add(2 * time.Hour))}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := jwt.NewWithClaims(tc.method, tc.claims).SignedString(tc.secret)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := auth.ParseToken(raw)
			if tc.valid {
				if err != nil || parsed != id {
					t.Fatalf("valid token rejected: %v", err)
				}
			} else if err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}
func TestUserJSONNeverExposesPasswordHash(t *testing.T) {
	data, err := json.Marshal(&ent.User{PasswordHash: "sensitive-hash"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "password_hash") || strings.Contains(string(data), "sensitive-hash") {
		t.Fatal("password hash leaked")
	}
}
func TestPasswordHashing(t *testing.T) {
	hash, err := services.HashPassword("TestPass123!")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "TestPass123!" || !strings.HasPrefix(hash, "$2") {
		t.Fatal("password was not bcrypt hashed")
	}
}
