package middleware

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/golang-jwt/jwt/v4"

	"github.com/leketech/mental-health-app/services"
	"github.com/leketech/mental-health-app/utils"
)

// RequireAccessToken accepts requests with a valid access token that has not
// been revoked by a logout. Refresh tokens are rejected.
func RequireAccessToken(db *sql.DB) fiber.Handler {
	refreshService := services.NewRefreshTokenService(db)

	return jwtware.New(jwtware.Config{
		SigningKey: utils.JWTSecret(),
		SuccessHandler: func(c *fiber.Ctx) error {
			token := c.Locals("user").(*jwt.Token)
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok || claims["typ"] != utils.AccessToken {
				return c.Status(401).JSON(fiber.Map{"error": "Invalid access token"})
			}
			userID, ok := claims["sub"].(float64)
			if !ok {
				return c.Status(401).JSON(fiber.Map{"error": "Invalid access token"})
			}

			revoked, err := refreshService.IsTokenBlacklisted(token.Raw)
			if err != nil {
				return c.Status(503).JSON(fiber.Map{"error": "Could not check the session. Please try again."})
			}
			if revoked {
				return c.Status(401).JSON(fiber.Map{"error": "Token has been revoked"})
			}

			c.Locals("userID", int(userID))
			return c.Next()
		},
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(401).JSON(fiber.Map{"error": "Missing or invalid access token"})
		},
	})
}
