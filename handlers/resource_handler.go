package handlers

import (
	"context"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"user-management-go/dto"
	"user-management-go/middlewares"
	"user-management-go/services"
)

type resourceService[T any, I services.Input] interface {
	List(context.Context, dto.Principal, int, int) ([]T, int, error)
	Get(context.Context, uuid.UUID, dto.Principal) (T, error)
	Create(context.Context, I, dto.Principal) (T, error)
	Update(context.Context, uuid.UUID, I, dto.Principal) (T, error)
	Delete(context.Context, uuid.UUID, dto.Principal) error
}

func RegisterResource[T any, I services.Input](api fiber.Router, path string, service resourceService[T, I], newInput func() I) {
	group := api.Group(path)
	group.Get("", func(c *fiber.Ctx) error {
		page, limit, err := Pagination(c)
		if err != nil {
			return err
		}
		items, total, err := service.List(c.UserContext(), middlewares.Principal(c), limit, (page-1)*limit)
		if err != nil {
			return err
		}
		if items == nil {
			items = make([]T, 0)
		}
		return c.JSON(fiber.Map{"success": true, "data": items, "meta": fiber.Map{"page": page, "limit": limit, "total": total}})
	})
	group.Post("", func(c *fiber.Ctx) error {
		input := newInput()
		if err := Decode(c, input); err != nil {
			return err
		}
		record, err := service.Create(c.UserContext(), input, middlewares.Principal(c))
		if err != nil {
			return err
		}
		return Success(c, 201, record)
	})
	group.Get("/:id", func(c *fiber.Ctx) error {
		id, err := resourceID(c)
		if err != nil {
			return err
		}
		record, err := service.Get(c.UserContext(), id, middlewares.Principal(c))
		if err != nil {
			return err
		}
		return Success(c, 200, record)
	})
	group.Patch("/:id", func(c *fiber.Ctx) error {
		id, err := resourceID(c)
		if err != nil {
			return err
		}
		input := newInput()
		if err := Decode(c, input); err != nil {
			return err
		}
		record, err := service.Update(c.UserContext(), id, input, middlewares.Principal(c))
		if err != nil {
			return err
		}
		return Success(c, 200, record)
	})
	group.Delete("/:id", func(c *fiber.Ctx) error {
		id, err := resourceID(c)
		if err != nil {
			return err
		}
		if err := service.Delete(c.UserContext(), id, middlewares.Principal(c)); err != nil {
			return err
		}
		return c.SendStatus(204)
	})
}
func resourceID(c *fiber.Ctx) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, dto.BadRequest("id must be a non-zero UUID")
	}
	return id, nil
}
