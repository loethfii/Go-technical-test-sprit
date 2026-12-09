package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"strings"
	"time"
	"user-management-go/dto"
	"user-management-go/ent"
	"user-management-go/services"
)

const accountKey = "authenticated_user"

func Authenticate(auth *services.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		parts := strings.Fields(c.Get(fiber.HeaderAuthorization))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return dto.Unauthorized()
		}
		account, expires, err := auth.AuthenticateSession(c.UserContext(), parts[1])
		if err != nil {
			return err
		}
		c.Locals(accountKey, account)
		c.Locals("authenticated_token_expiry", expires)
		return c.Next()
	}
}
func Account(c *fiber.Ctx) *ent.User { account, _ := c.Locals(accountKey).(*ent.User); return account }
func Principal(c *fiber.Ctx) dto.Principal {
	account := Account(c)
	return dto.Principal{ID: account.ID, Role: string(account.Role)}
}

func TokenExpiry(c *fiber.Ctx) time.Time {
	expires, _ := c.Locals("authenticated_token_expiry").(time.Time)
	return expires
}
