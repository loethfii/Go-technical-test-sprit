package handlers

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"user-management-go/dto"
	"user-management-go/ent"
)

func Success(c *fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(fiber.Map{"success": true, "data": data})
}
func Decode(c *fiber.Ctx, dst any) error {
	if !c.Is("json") {
		return dto.BadRequest("Content-Type must be application/json")
	}
	body := bytes.TrimSpace(c.Body())
	if len(body) == 0 || body[0] != '{' {
		return dto.BadRequest("Request body must be a JSON object")
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return dto.BadRequest("Invalid JSON body or unsupported field")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return dto.BadRequest("Request body must contain one JSON object")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil || len(fields) == 0 {
		return dto.BadRequest("Request body cannot be empty")
	}
	return nil
}
func Pagination(c *fiber.Ctx) (int, int, error) {
	page, limit := 1, 20
	var err error
	if value := c.Query("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil || page < 1 || page > 1000000 {
			return 0, 0, dto.BadRequest("page must be between 1 and 1000000")
		}
	}
	if value := c.Query("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil || limit < 1 || limit > 100 {
			return 0, 0, dto.BadRequest("limit must be between 1 and 100")
		}
	}
	return page, limit, nil
}
func ErrorHandler(c *fiber.Ctx, err error) error {
	status, code, message := 500, "internal_error", "An internal error occurred"
	var api *dto.APIError
	var pg *pgconn.PgError
	var http *fiber.Error
	switch {
	case errors.As(err, &api):
		status, code, message = api.Status, api.Code, api.Message
	case ent.IsNotFound(err):
		status, code, message = 404, "not_found", "Record not found"
	case errors.As(err, &pg):
		switch pg.Code {
		case "40P01", "40001", "55P03":
			status, code, message = 409, "concurrent_update", "Concurrent change; retry the request"
		case "23505":
			status, code, message = 409, "duplicate", "A record with this unique value already exists"
		case "23P01":
			status, code, message = 409, "booking_conflict", "The room is already booked for that time"
		case "23503":
			status, code, message = 422, "invalid_reference", "A referenced record is invalid or still in use"
		case "23514", "23502", "22P02", "22001":
			status, code, message = 422, "invalid_data", "The data violates a database constraint"
		}
	case ent.IsValidationError(err):
		status, code, message = 400, "invalid_request", "One or more fields are invalid"
	case ent.IsConstraintError(err):
		status, code, message = 409, "constraint_conflict", "The data conflicts with an existing record or constraint"
	case errors.As(err, &http):
		status, code, message = http.Code, "http_error", http.Message
	}
	if status == 500 {
		log.Printf("request failed: %T", err)
	}
	return c.Status(status).JSON(fiber.Map{"success": false, "error": fiber.Map{"code": code, "message": message}})
}
