package emailer

import (
	"errors"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

// EmailPath is the only path the Emailer serves.
const EmailPath = "/Emailer/email"

// NewHandler serves POST /Emailer/email with Fiber: 204 for a valid email, 400 for a malformed body, 405 for any
// other method, and 404 for any other path. Fiber runs on fasthttp, so it is served through the net/http adaptor.
func NewHandler() http.Handler {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.All(EmailPath, handleEmail)
	return adaptor.FiberApp(app)
}

func handleEmail(c *fiber.Ctx) error {
	if c.Method() != fiber.MethodPost {
		return writeStatus(c, http.StatusMethodNotAllowed)
	}
	email, err := ParseEmail(c.Body())
	if errors.Is(err, ErrMalformedEmail) {
		log.Printf("Rejected malformed email request: %v", err)
		return writeStatus(c, http.StatusBadRequest)
	}
	if err != nil {
		return writeStatus(c, http.StatusInternalServerError)
	}
	log.Printf("Received email for %s with subject %q: %s", email.Email, email.Subject, email.Body)
	return writeStatus(c, http.StatusNoContent)
}

func writeStatus(c *fiber.Ctx, status int) error {
	c.Set("Content-Type", "application/json")
	return c.SendStatus(status)
}
