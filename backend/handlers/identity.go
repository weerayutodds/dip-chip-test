package handlers

import (
	"regexp"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/tnl/dip-chip-backend/models"
	"github.com/tnl/dip-chip-backend/store"
)

var cidRegex = regexp.MustCompile(`^\d{13}$`)

// VerifyIdentityRequest is the request body for POST /identity/verify.
type VerifyIdentityRequest struct {
	CardData models.CardData `json:"cardData"`
}

// VerifyIdentityResponse is the response for POST /identity/verify.
type VerifyIdentityResponse struct {
	Verified   bool             `json:"verified"`
	Customer   *models.Customer `json:"customer,omitempty"`
	IsNew      bool             `json:"isNew"`
	Message    string           `json:"message"`
}

// VerifyIdentity handles POST /identity/verify.
// It validates the card data, detects duplicates, and upserts the customer record.
func VerifyIdentity(c *fiber.Ctx) error {
	var req VerifyIdentityRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	cd := req.CardData
	if !cidRegex.MatchString(cd.CID) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid CID format"})
	}
	if cd.FirstNameTH == "" || cd.LastNameTH == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name fields are required"})
	}

	existing := store.FindCustomerByCID(cd.CID)
	isNew := existing == nil

	var customer *models.Customer
	if isNew {
		customer = &models.Customer{
			ID:          uuid.NewString(),
			CID:         cd.CID,
			FirstNameTH: cd.FirstNameTH,
			LastNameTH:  cd.LastNameTH,
			FirstNameEN: cd.FirstNameEN,
			LastNameEN:  cd.LastNameEN,
			BirthDate:   cd.BirthDate,
			Gender:      cd.Gender,
			Address:     cd.Address,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}
		store.SaveCustomer(customer)
	} else {
		existing.FirstNameTH = cd.FirstNameTH
		existing.LastNameTH  = cd.LastNameTH
		existing.FirstNameEN = cd.FirstNameEN
		existing.LastNameEN  = cd.LastNameEN
		existing.BirthDate   = cd.BirthDate
		existing.Gender      = cd.Gender
		existing.Address     = cd.Address
		existing.UpdatedAt   = time.Now()
		store.SaveCustomer(existing)
		customer = existing
	}

	msg := "Identity verified — existing customer"
	if isNew {
		msg = "Identity verified — new customer registered"
	}

	return c.JSON(VerifyIdentityResponse{
		Verified: true,
		Customer: customer,
		IsNew:    isNew,
		Message:  msg,
	})
}
