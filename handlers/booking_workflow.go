package handlers

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"user-management-go/dto"
	"user-management-go/ent/booking"
	"user-management-go/middlewares"
	"user-management-go/services"
)

func queryTime(c *fiber.Ctx, name string) (*time.Time, error) {
	value := c.Query(name)
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil || parsed.IsZero() {
		return nil, dto.BadRequest(name + " must be an RFC3339 timestamp")
	}
	return &parsed, nil
}
func queryRoom(c *fiber.Ctx) (*uuid.UUID, error) {
	value := c.Query("room_id")
	if value == "" {
		return nil, nil
	}
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return nil, dto.BadRequest("room_id must be a non-zero UUID")
	}
	return &id, nil
}
func bookingFilters(c *fiber.Ctx) (dto.BookingFilter, error) {
	var f dto.BookingFilter
	var err error
	if f.StartsAt, err = queryTime(c, "starts_at"); err != nil {
		return f, err
	}
	if f.EndsAt, err = queryTime(c, "ends_at"); err != nil {
		return f, err
	}
	if f.StartsAt != nil && f.EndsAt != nil && !f.EndsAt.After(*f.StartsAt) {
		return f, dto.BadRequest("ends_at must be later than starts_at")
	}
	if f.RoomID, err = queryRoom(c); err != nil {
		return f, err
	}
	if text := c.Query("status"); text != "" {
		status := booking.Status(text)
		if booking.StatusValidator(status) != nil {
			return f, dto.BadRequest("Invalid status")
		}
		f.Status = &status
	}
	return f, nil
}
func pageResult[T any](c *fiber.Ctx, rows []T, total, page, limit int) error {
	if rows == nil {
		rows = make([]T, 0)
	}
	return c.JSON(fiber.Map{"success": true, "data": rows, "meta": fiber.Map{"page": page, "limit": limit, "total": total}})
}
func cancelReason(c *fiber.Ctx) (string, error) {
	var in dto.CancelBookingInput
	if err := Decode(c, &in); err != nil {
		return "", err
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || len(reason) > 1000 {
		return "", dto.BadRequest("reason must contain 1–1000 bytes")
	}
	return reason, nil
}
func RegisterBookingActions(api fiber.Router, b *services.BookingWorkflow, s *services.SeriesWorkflow) {
	// Literal availability route must precede the generic /rooms/:id route.
	api.Get("/rooms/availability", func(c *fiber.Ctx) error {
		start, err := queryTime(c, "starts_at")
		if err != nil {
			return err
		}
		end, err := queryTime(c, "ends_at")
		if err != nil {
			return err
		}
		if start == nil || end == nil || !end.After(*start) {
			return dto.BadRequest("starts_at and ends_at are required with ends_at > starts_at")
		}
		capacity := 1
		if v := c.Query("capacity"); v != "" {
			capacity, err = strconv.Atoi(v)
			if err != nil || capacity < 1 || capacity > 1000000 {
				return dto.BadRequest("capacity must be between 1 and 1000000")
			}
		}
		page, limit, err := Pagination(c)
		if err != nil {
			return err
		}
		rows, total, err := b.Availability(c.UserContext(), dto.AvailabilityFilter{StartsAt: *start, EndsAt: *end, Capacity: capacity}, limit, (page-1)*limit)
		if err != nil {
			return err
		}
		return pageResult(c, rows, total, page, limit)
	})
	api.Get("/bookings", func(c *fiber.Ctx) error {
		f, err := bookingFilters(c)
		if err != nil {
			return err
		}
		page, limit, err := Pagination(c)
		if err != nil {
			return err
		}
		rows, total, err := b.ListFiltered(c.UserContext(), middlewares.Principal(c), f, limit, (page-1)*limit)
		if err != nil {
			return err
		}
		return pageResult(c, rows, total, page, limit)
	})
	api.Get("/bookings/:id/history", func(c *fiber.Ctx) error {
		id, err := resourceID(c)
		if err != nil {
			return err
		}
		page, limit, err := Pagination(c)
		if err != nil {
			return err
		}
		rows, total, err := b.History(c.UserContext(), id, middlewares.Principal(c), limit, (page-1)*limit)
		if err != nil {
			return err
		}
		return pageResult(c, rows, total, page, limit)
	})
	api.Post("/bookings/:id/check-in", func(c *fiber.Ctx) error {
		id, err := resourceID(c)
		if err != nil {
			return err
		}
		body := bytes.TrimSpace(c.Body())
		if len(body) > 0 {
			if !c.Is("json") {
				return dto.BadRequest("Content-Type must be application/json")
			}
			var fields map[string]json.RawMessage
			if body[0] != '{' || json.Unmarshal(body, &fields) != nil || len(fields) != 0 {
				return dto.BadRequest("Check-in does not accept input fields")
			}
		}
		item, err := b.CheckIn(c.UserContext(), id, middlewares.Principal(c))
		if err != nil {
			return err
		}
		return Success(c, 200, item)
	})
	api.Post("/bookings/:id/cancel", func(c *fiber.Ctx) error {
		id, err := resourceID(c)
		if err != nil {
			return err
		}
		reason, err := cancelReason(c)
		if err != nil {
			return err
		}
		item, err := b.Cancel(c.UserContext(), id, middlewares.Principal(c), reason)
		if err != nil {
			return err
		}
		return Success(c, 200, item)
	})
	api.Post("/booking-series/:id/cancel", func(c *fiber.Ctx) error {
		id, err := resourceID(c)
		if err != nil {
			return err
		}
		reason, err := cancelReason(c)
		if err != nil {
			return err
		}
		n, err := s.Cancel(c.UserContext(), id, middlewares.Principal(c), reason)
		if err != nil {
			return err
		}
		return Success(c, 200, fiber.Map{"series_id": id, "cancelled_count": n})
	})
}
