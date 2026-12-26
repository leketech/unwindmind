package routes

import (
	"database/sql"
	"log"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/leketech/mental-health-app/models"
)

// GetJournals returns the user's journals, newest first
func GetJournals(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		journals, err := loadJournals(db, c.Locals("userID").(int))
		if err != nil {
			log.Printf("DB error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch journals"})
		}
		return c.JSON(journals)
	}
}

func loadJournals(db *sql.DB, userID int) ([]models.Journal, error) {
	rows, err := db.Query(`SELECT id, user_id, title, body, created_at FROM journals
		WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	journals := []models.Journal{}
	for rows.Next() {
		var x models.Journal
		if err := rows.Scan(&x.ID, &x.UserID, &x.Title, &x.Body, &x.CreatedAt); err != nil {
			return nil, err
		}
		journals = append(journals, x)
	}
	return journals, rows.Err()
}

func CreateJournal(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user ID from JWT context
		userID, ok := c.Locals("userID").(int)
		if !ok {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: invalid user context"})
		}

		type Request struct {
			Title string `json:"title" validate:"required,max=100"`
			Body  string `json:"body" validate:"required"`
		}

		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// Validate input lengths
		if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Body) == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Title and body are required"})
		}
		if len([]rune(req.Title)) > 100 {
			return c.Status(400).JSON(fiber.Map{"error": "Title must be 100 characters or less"})
		}
		if len([]rune(req.Body)) > 5000 {
			return c.Status(400).JSON(fiber.Map{"error": "Body must be 5000 characters or less"})
		}

		query := `INSERT INTO journals (user_id, title, body, created_at) VALUES ($1, $2, $3, $4) RETURNING id`
		var id int
		err := db.QueryRow(query, userID, req.Title, req.Body, time.Now()).Scan(&id)
		if err != nil {
			log.Printf("Insert error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to save journal"})
		}

		return c.Status(201).JSON(fiber.Map{
			"message": "Journal entry created",
			"id":      id,
			"title":   req.Title,
		})
	}
}

// UpdateJournal updates an existing journal entry for the authenticated user
func UpdateJournal(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user ID from JWT context
		userID, ok := c.Locals("userID").(int)
		if !ok {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: invalid user context"})
		}

		// Get journal ID from URL parameter
		journalID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid journal ID"})
		}

		type Request struct {
			Title string `json:"title" validate:"required,max=100"`
			Body  string `json:"body" validate:"required"`
		}

		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}

		// Validate input lengths
		if strings.TrimSpace(req.Title) == "" || strings.TrimSpace(req.Body) == "" {
			return c.Status(400).JSON(fiber.Map{"error": "Title and body are required"})
		}
		if len([]rune(req.Title)) > 100 {
			return c.Status(400).JSON(fiber.Map{"error": "Title must be 100 characters or less"})
		}
		if len([]rune(req.Body)) > 5000 {
			return c.Status(400).JSON(fiber.Map{"error": "Body must be 5000 characters or less"})
		}

		// Update only if the journal belongs to the authenticated user
		query := `UPDATE journals SET title = $1, body = $2 WHERE id = $3 AND user_id = $4`
		result, err := db.Exec(query, req.Title, req.Body, journalID, userID)
		if err != nil {
			log.Printf("Update error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to update journal"})
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Printf("RowsAffected error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to verify update"})
		}

		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Journal not found or access denied"})
		}

		return c.JSON(fiber.Map{
			"message": "Journal updated successfully",
			"id":      journalID,
		})
	}
}

// DeleteJournal deletes a journal entry for the authenticated user
func DeleteJournal(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Get user ID from JWT context
		userID, ok := c.Locals("userID").(int)
		if !ok {
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized: invalid user context"})
		}

		// Get journal ID from URL parameter
		journalID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid journal ID"})
		}

		// Delete only if the journal belongs to the authenticated user
		query := `DELETE FROM journals WHERE id = $1 AND user_id = $2`
		result, err := db.Exec(query, journalID, userID)
		if err != nil {
			log.Printf("Delete error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to delete journal"})
		}

		rowsAffected, err := result.RowsAffected()
		if err != nil {
			log.Printf("RowsAffected error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to verify deletion"})
		}

		if rowsAffected == 0 {
			return c.Status(404).JSON(fiber.Map{"error": "Journal not found or access denied"})
		}

		return c.JSON(fiber.Map{
			"message": "Journal deleted successfully",
		})
	}
}
