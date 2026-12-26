package routes

import (
	"database/sql"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/leketech/mental-health-app/models"
)

// GetUserProfile returns the account details and entry counts of the user
func GetUserProfile(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		profile, err := loadProfile(db, c.Locals("userID").(int))
		if err != nil {
			log.Printf("Profile query error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to load profile"})
		}
		return c.JSON(profile)
	}
}

// UpdateUserProfile changes the name and email of the user
func UpdateUserProfile(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("userID").(int)
		var req struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
		}
		name, email, problem := cleanNameAndEmail(req.Name, req.Email)
		if problem != "" {
			return c.Status(400).JSON(fiber.Map{"error": problem})
		}

		_, err := db.Exec(`UPDATE users SET name = $1, email = $2 WHERE id = $3`, name, email, userID)
		if isDuplicate(err) {
			return c.Status(409).JSON(fiber.Map{"error": "Email already exists"})
		}
		if err != nil {
			log.Printf("Profile update error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to update profile"})
		}

		profile, err := loadProfile(db, userID)
		if err != nil {
			log.Printf("Profile query error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to load profile"})
		}
		return c.JSON(profile)
	}
}

// GetUserStats returns how often each mood was logged and the number of
// entries on each of the last 7 days
func GetUserStats(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("userID").(int)

		moods, err := countRows(db, "mood", `
			SELECT mood, COUNT(*) AS total FROM moods WHERE user_id = $1
			GROUP BY mood ORDER BY total DESC, mood`, userID)
		if err != nil {
			log.Printf("Mood stats error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch statistics"})
		}

		activity, err := countRows(db, "date", `
			SELECT TO_CHAR(created_at, 'YYYY-MM-DD"T00:00:00"') AS day, COUNT(*) FROM (
				SELECT created_at FROM moods WHERE user_id = $1
				UNION ALL
				SELECT created_at FROM journals WHERE user_id = $1
			) AS entries
			WHERE created_at >= NOW() - INTERVAL '7 days'
			GROUP BY day ORDER BY day DESC`, userID)
		if err != nil {
			log.Printf("Recent activity error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to fetch statistics"})
		}
		for _, day := range activity {
			day["entries"] = day["count"]
			delete(day, "count")
		}

		return c.JSON(fiber.Map{"mood_statistics": moods, "recent_activity": activity})
	}
}

// ExportUserData returns everything stored about the user
func ExportUserData(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("userID").(int)

		profile, err := loadProfile(db, userID)
		var moods []models.Mood
		if err == nil {
			moods, err = loadMoods(db, userID)
		}
		var journals []models.Journal
		if err == nil {
			journals, err = loadJournals(db, userID)
		}
		if err != nil {
			log.Printf("Export error: %v", err)
			return c.Status(500).JSON(fiber.Map{"error": "Failed to export data"})
		}
		return c.JSON(fiber.Map{
			"exported_at": time.Now().UTC(),
			"profile":     profile,
			"moods":       moods,
			"journals":    journals,
		})
	}
}

func loadProfile(db *sql.DB, userID int) (fiber.Map, error) {
	var name, email string
	var createdAt time.Time
	var moods, journals int
	err := db.QueryRow(`
		SELECT name, email, created_at,
			(SELECT COUNT(*) FROM moods WHERE user_id = users.id),
			(SELECT COUNT(*) FROM journals WHERE user_id = users.id)
		FROM users WHERE id = $1`, userID).Scan(&name, &email, &createdAt, &moods, &journals)
	if err != nil {
		return nil, err
	}
	return fiber.Map{
		"user_id":         userID,
		"name":            name,
		"email":           email,
		"member_since":    createdAt.Format("2006-01-02"),
		"mood_entries":    moods,
		"journal_entries": journals,
	}, nil
}

// countRows runs a query that returns a label and a count per row
func countRows(db *sql.DB, label, query string, userID int) ([]fiber.Map, error) {
	rows, err := db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []fiber.Map{}
	for rows.Next() {
		var value string
		var count int
		if err := rows.Scan(&value, &count); err != nil {
			return nil, err
		}
		result = append(result, fiber.Map{label: value, "count": count})
	}
	return result, rows.Err()
}
