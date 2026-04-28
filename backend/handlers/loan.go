package handlers

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/tnl/dip-chip-backend/models"
	"github.com/tnl/dip-chip-backend/store"
)

const ruleVersion = "v1.0.0"

// LoanPrecheckRequest is the request body for POST /loan/precheck.
type LoanPrecheckRequest struct {
	CID            string  `json:"cid"`
	RequestedAmount float64 `json:"requestedAmount"`
}

// LoanPrecheck handles POST /loan/precheck.
// Applies basic eligibility rules and returns a pre-qualification result.
func LoanPrecheck(c *fiber.Ctx) error {
	var req LoanPrecheckRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	if !cidRegex.MatchString(req.CID) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid CID format"})
	}

	customer := store.FindCustomerByCID(req.CID)
	if customer == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "customer not found — verify identity first"})
	}

	result := applyLoanRules(customer, req.RequestedAmount)
	return c.JSON(result)
}

// applyLoanRules runs the basic rule engine for loan pre-qualification.
func applyLoanRules(customer *models.Customer, requested float64) models.LoanPrecheckResult {
	age := calculateAge(customer.BirthDate)

	if age < 20 {
		return models.LoanPrecheckResult{
			CID:         customer.CID,
			Eligible:    false,
			Reason:      "Applicant must be at least 20 years old",
			RuleVersion: ruleVersion,
		}
	}
	if age > 65 {
		return models.LoanPrecheckResult{
			CID:         customer.CID,
			Eligible:    false,
			Reason:      "Applicant must be 65 years old or younger",
			RuleVersion: ruleVersion,
		}
	}

	// Basic max amount based on age tier
	var maxAmount float64
	switch {
	case age >= 20 && age < 30:
		maxAmount = 100_000
	case age >= 30 && age < 50:
		maxAmount = 500_000
	default:
		maxAmount = 300_000
	}

	if requested > 0 && requested > maxAmount {
		return models.LoanPrecheckResult{
			CID:         customer.CID,
			Eligible:    false,
			MaxAmount:   maxAmount,
			Reason:      "Requested amount exceeds pre-qualification limit",
			RuleVersion: ruleVersion,
		}
	}

	return models.LoanPrecheckResult{
		CID:         customer.CID,
		Eligible:    true,
		MaxAmount:   maxAmount,
		RuleVersion: ruleVersion,
	}
}

// calculateAge computes age in years from a YYYY-MM-DD birth date string.
func calculateAge(birthDate string) int {
	if len(birthDate) != 10 {
		return 0
	}
	year, _ := strconv.Atoi(birthDate[:4])
	month, _ := strconv.Atoi(birthDate[5:7])
	day, _ := strconv.Atoi(birthDate[8:10])

	now := time.Now()
	age := now.Year() - year
	if now.Month() < time.Month(month) || (now.Month() == time.Month(month) && now.Day() < day) {
		age--
	}
	return age
}
