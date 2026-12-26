package routes

import (
	"database/sql"
	"errors"
	"log"
	"net/mail"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"github.com/leketech/mental-health-app/services"
	"github.com/leketech/mental-health-app/utils"
)

// Login checks the email and password and returns access and refresh tokens
func Login(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		var user struct {
			ID    int    `json:"id"`
			Name  string `json:"name"`
			Email string `json:"email"`
		}
		var passwordHash string
		err := db.QueryRow(
			`SELECT id, name, email, password_hash FROM users WHERE LOWER(email) = LOWER($1)`,
			strings.TrimSpace(req.Email)).Scan(&user.ID, &user.Name, &user.Email, &passwordHash)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			log.Printf("Login query error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Internal server error"})
		}
		if err != nil || bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)) != nil {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
		}

		tokens, err := issueTokens(db, user.ID)
		if err != nil {
			log.Printf("Could not issue tokens: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Internal server error"})
		}
		tokens["message"] = "Login successful"
		tokens["user"] = user
		return c.JSON(tokens)
	}
}

// Register creates an account
func Register(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}
		name, email, problem := cleanNameAndEmail(req.Name, req.Email)
		if problem == "" && len(req.Password) < 6 {
			problem = "Password must be at least 6 characters"
		}
		if problem == "" && len(req.Password) > 72 {
			problem = "Password must be 72 characters or less"
		}
		if problem != "" {
			return c.Status(400).JSON(fiber.Map{"error": problem})
		}

		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Could not create user"})
		}

		var userID int
		err = db.QueryRow(
			`INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING id`,
			name, email, string(hashed)).Scan(&userID)
		if isDuplicate(err) {
			return c.Status(409).JSON(fiber.Map{"error": "Email already exists"})
		}
		if err != nil {
			log.Printf("Registration error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Could not create user"})
		}
		return c.Status(201).JSON(fiber.Map{
			"message": "User registered successfully",
			"user_id": userID,
			"email":   email,
		})
	}
}

// RefreshToken swaps a refresh token for a new pair. Each one works once.
func RefreshToken(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		userID, err := services.NewRefreshTokenService(db).UseRefreshToken(req.RefreshToken)
		if errors.Is(err, services.ErrInvalidRefreshToken) {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid or expired refresh token"})
		}
		if err != nil {
			log.Printf("Refresh error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Internal server error"})
		}

		tokens, err := issueTokens(db, userID)
		if err != nil {
			log.Printf("Could not issue tokens: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Internal server error"})
		}
		return c.JSON(tokens)
	}
}

// Logout revokes the current access token and the refresh token that was sent,
// or every refresh token of the user when logout_all is true.
func Logout(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req struct {
			RefreshToken string `json:"refresh_token"`
			LogoutAll    bool   `json:"logout_all"`
		}
		if len(c.Body()) > 0 {
			if err := c.BodyParser(&req); err != nil {
				return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
			}
		}

		userID := c.Locals("userID").(int)
		service := services.NewRefreshTokenService(db)

		err := service.BlacklistAccessToken(c.Locals("user").(*jwt.Token).Raw)
		if err == nil && req.LogoutAll {
			err = service.RevokeAllUserTokens(userID)
		} else if err == nil && req.RefreshToken != "" {
			err = service.RevokeRefreshToken(userID, req.RefreshToken)
		}
		if err != nil {
			log.Printf("Logout error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Could not log out"})
		}
		return c.JSON(fiber.Map{"message": "Logged out successfully"})
	}
}

func issueTokens(db *sql.DB, userID int) (fiber.Map, error) {
	pair, err := utils.GenerateTokenPair(userID)
	if err != nil {
		return nil, err
	}
	if err := services.NewRefreshTokenService(db).StoreRefreshToken(userID, pair.RefreshToken); err != nil {
		return nil, err
	}
	return fiber.Map{
		"access_token":  pair.AccessToken,
		"refresh_token": pair.RefreshToken,
		"expires_in":    pair.ExpiresIn,
	}, nil
}

// cleanNameAndEmail trims both values and says what is wrong with them, if anything.
func cleanNameAndEmail(name, email string) (string, string, string) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))
	if name == "" || len([]rune(name)) > 100 {
		return "", "", "Name must be between 1 and 100 characters"
	}
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email || len(email) > 255 {
		return "", "", "Enter a valid email address"
	}
	return name, email, ""
}

func isDuplicate(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
