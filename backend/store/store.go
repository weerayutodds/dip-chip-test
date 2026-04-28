// Package store provides a simple in-memory data store.
// Replace with a real database (e.g. PostgreSQL) for production.
package store

import (
	"sync"

	"github.com/tnl/dip-chip-backend/models"
)

var (
	mu        sync.RWMutex
	customers = map[string]*models.Customer{} // keyed by CID
	leads     = map[string]*models.Lead{}     // keyed by lead ID
)

func FindCustomerByCID(cid string) *models.Customer {
	mu.RLock()
	defer mu.RUnlock()
	return customers[cid]
}

func SaveCustomer(c *models.Customer) {
	mu.Lock()
	defer mu.Unlock()
	customers[c.CID] = c
}

func SaveLead(l *models.Lead) {
	mu.Lock()
	defer mu.Unlock()
	leads[l.ID] = l
}

func GetLeadsByCustomerID(customerID string) []*models.Lead {
	mu.RLock()
	defer mu.RUnlock()
	var result []*models.Lead
	for _, l := range leads {
		if l.CustomerID == customerID {
			result = append(result, l)
		}
	}
	return result
}
