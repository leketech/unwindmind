package routes

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	openai "github.com/sashabaranov/go-openai"
)

const chatPrompt = "You are a compassionate wellbeing assistant. Respond kindly and briefly. " +
	"You are not a therapist and must not diagnose or advise on medication. " +
	"If the user mentions suicide, self-harm or being in danger, encourage them to contact " +
	"their local emergency number or a crisis line right away, and to reach out to someone they trust."

// ChatHandler sends one message to OpenAI and returns the reply. The feature is
// off until OPENAI_API_KEY is set.
func ChatHandler(c *fiber.Ctx) error {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return c.Status(503).JSON(fiber.Map{"error": "AI chat is not set up on this server."})
	}

	var req struct {
		Message string `json:"message"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}
	message := strings.TrimSpace(req.Message)
	if message == "" || len(message) > 2000 {
		return c.Status(400).JSON(fiber.Map{"error": "Message must be between 1 and 2000 characters"})
	}

	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = openai.GPT4oMini
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp, err := openai.NewClient(apiKey).CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model: model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: chatPrompt},
			{Role: openai.ChatMessageRoleUser, Content: message},
		},
		MaxTokens: 300,
	})
	if err != nil || len(resp.Choices) == 0 {
		log.Printf("AI request failed: %v", err)
		return c.Status(502).JSON(fiber.Map{"error": "The AI assistant did not respond. Please try again."})
	}
	return c.JSON(fiber.Map{"reply": resp.Choices[0].Message.Content})
}
