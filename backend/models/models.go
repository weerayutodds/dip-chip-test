package models

import "time"

// CardData represents the personal data read from a DIP chip ID card.
type CardData struct {
	CID         string  `json:"cid"`
	FirstNameTH string  `json:"firstNameTH"`
	LastNameTH  string  `json:"lastNameTH"`
	FirstNameEN string  `json:"firstNameEN"`
	LastNameEN  string  `json:"lastNameEN"`
	BirthDate   string  `json:"birthDate"`
	Gender      string  `json:"gender"`
	Address     Address `json:"address,omitempty"`
}

// Address represents a Thai address parsed from the card.
type Address struct {
	HouseNo  string `json:"houseNo"`
	District string `json:"district"`
	Province string `json:"province"`
}

// Customer is the stored customer profile.
type Customer struct {
	ID          string    `json:"id"`
	CID         string    `json:"cid"`
	FirstNameTH string    `json:"firstNameTH"`
	LastNameTH  string    `json:"lastNameTH"`
	FirstNameEN string    `json:"firstNameEN"`
	LastNameEN  string    `json:"lastNameEN"`
	BirthDate   string    `json:"birthDate"`
	Gender      string    `json:"gender"`
	Address     Address   `json:"address"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// Lead is a sales lead linked to a customer.
type Lead struct {
	ID         string    `json:"id"`
	CustomerID string    `json:"customerId"`
	CID        string    `json:"cid"`
	Product    string    `json:"product"`
	Status     string    `json:"status"` // NEW, IN_PROGRESS, CONVERTED, REJECTED
	CreatedAt  time.Time `json:"createdAt"`
}

// LoanPrecheckResult is the result of a loan pre-qualification check.
type LoanPrecheckResult struct {
	CID         string  `json:"cid"`
	Eligible    bool    `json:"eligible"`
	MaxAmount   float64 `json:"maxAmount"`
	Reason      string  `json:"reason,omitempty"`
	RuleVersion string  `json:"ruleVersion"`
}
