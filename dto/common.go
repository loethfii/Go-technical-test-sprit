package dto

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// Field distinguishes omitted values from explicit JSON null in PATCH requests.
type Field[T any] struct {
	Set   bool
	Null  bool
	Value T
}

func (f *Field[T]) UnmarshalJSON(data []byte) error {
	f.Set = true
	f.Null = bytes.Equal(bytes.TrimSpace(data), []byte("null"))
	if f.Null {
		var zero T
		f.Value = zero
		return nil
	}
	return json.Unmarshal(data, &f.Value)
}
func Present[T any](value T) Field[T] { return Field[T]{Set: true, Value: value} }
func Required[T any](f Field[T], create, defaulted bool, name string) error {
	if f.Null || (create && !defaulted && !f.Set) {
		return fmt.Errorf("%s is required and cannot be null", name)
	}
	return nil
}
func Text(f Field[string], max int, name string) error {
	if !f.Set || f.Null {
		return nil
	}
	if strings.TrimSpace(f.Value) == "" {
		return fmt.Errorf("%s cannot be blank", name)
	}
	if max > 0 && utf8.RuneCountInString(f.Value) > max {
		return fmt.Errorf("%s exceeds %d characters", name, max)
	}
	return nil
}
func Identifier(f Field[uuid.UUID], name string) error {
	if f.Set && !f.Null && f.Value == uuid.Nil {
		return fmt.Errorf("%s must be a non-zero UUID", name)
	}
	return nil
}
func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || len(email) > 254 {
		return "", fmt.Errorf("email must be a valid email address")
	}
	return email, nil
}
func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 72 {
		return fmt.Errorf("password must contain 8 to 72 bytes")
	}
	return nil
}

type Principal struct {
	ID   uuid.UUID
	Role string
}

func (p Principal) IsAdmin() bool { return p.Role == "ADMIN" }

type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string     { return e.Message }
func BadRequest(message string) error { return &APIError{400, "invalid_request", message} }
func Forbidden() error {
	return &APIError{403, "forbidden", "You do not have permission to perform this action"}
}
func Unauthorized() error {
	return &APIError{401, "unauthorized", "Authentication is required or credentials are invalid"}
}
func Conflict(message string) error { return &APIError{409, "conflict", message} }
