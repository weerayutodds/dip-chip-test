package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/tnl/dip-chip-backend/models"
	"github.com/tnl/dip-chip-backend/store"
)

// CreateLeadRequest is the request body for POST /leads.
type CreateLeadRequest struct {
	CID     string `json:"cid"`
	Product string `json:"product"`
}

// CreateLead handles POST /leads.
func CreateLead(c *fiber.Ctx) error {
	var req CreateLeadRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if !cidRegex.MatchString(req.CID) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid CID format"})
	}
	if req.Product == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "product is required"})
	}

	customer := store.FindCustomerByCID(req.CID)
	if customer == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "customer not found — verify identity first"})
	}

	lead := &models.Lead{
		ID:         uuid.NewString(),
		CustomerID: customer.ID,
		CID:        req.CID,
		Product:    req.Product,
		Status:     "NEW",
		CreatedAt:  time.Now(),
	}
	store.SaveLead(lead)

	return c.Status(fiber.StatusCreated).JSON(lead)
}
