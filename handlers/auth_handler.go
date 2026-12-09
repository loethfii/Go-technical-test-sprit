package handlers

import (
	"github.com/gofiber/fiber/v2"
	"user-management-go/dto"
	"user-management-go/middlewares"
	"user-management-go/services"
)

type AuthHandler struct{ Service *services.AuthService }

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var input struct {
		FullName string `json:"full_name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := Decode(c, &input); err != nil {
		return err
	}
	result, err := h.Service.Register(c.UserContext(), input.FullName, input.Email, input.Password)
	if err != nil {
		return err
	}
	return Success(c, 201, result)
}
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := Decode(c, &input); err != nil {
		return err
	}
	if input.Email == "" || input.Password == "" {
		return dto.BadRequest("email and password are required")
	}
	if len(input.Password) > 72 {
		return dto.Unauthorized()
	}
	result, err := h.Service.Login(c.UserContext(), input.Email, input.Password)
	if err != nil {
		return err
	}
	return Success(c, 200, result)
}
func (h *AuthHandler) Me(c *fiber.Ctx) error {
	profile, err := h.Service.Me(c.UserContext(), middlewares.Account(c), middlewares.TokenExpiry(c))
	if err != nil {
		return err
	}
	return Success(c, 200, profile)
}
