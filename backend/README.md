# DIP Chip Backend

Go Fiber backend for identity verification, lead management, and loan pre-qualification. Consumes card data forwarded from the frontend after it is read by the local agent.

## Requirements

- Go 1.22+

## Setup

```bash
go mod tidy
```

## Run

```bash
go run .
```

Starts on `http://0.0.0.0:8080`.

Set a custom port with the `PORT` environment variable:

```bash
PORT=9090 go run .
```

## Build

```bash
go build -o dip-chip-backend .
./dip-chip-backend
```

## API

All endpoints are prefixed with `/api/v1`.

---

### GET /health

```json
{ "status": "UP" }
```

---

### POST /api/v1/identity/verify

Validates card data, registers a new customer, or updates an existing one.

**Request:**

```json
{
  "cardData": {
    "cid": "1234567890123",
    "firstNameTH": "สมชาย",
    "lastNameTH": "ใจดี",
    "firstNameEN": "Somchai",
    "lastNameEN": "Jaidee",
    "birthDate": "1990-01-15",
    "gender": "M",
    "address": {
      "houseNo": "123",
      "district": "คลองเตย",
      "province": "กรุงเทพมหานคร"
    }
  }
}
```

**Response:**

```json
{
  "verified": true,
  "isNew": true,
  "message": "Identity verified — new customer registered",
  "customer": {
    "id": "uuid",
    "cid": "1234567890123",
    ...
  }
}
```

---

### POST /api/v1/leads

Creates a new sales lead for an existing customer. Requires identity to be verified first.

**Request:**

```json
{
  "cid": "1234567890123",
  "product": "PERSONAL_LOAN"
}
```

**Response `201 Created`:**

```json
{
  "id": "uuid",
  "customerId": "uuid",
  "cid": "1234567890123",
  "product": "PERSONAL_LOAN",
  "status": "NEW",
  "createdAt": "2026-04-27T10:00:00Z"
}
```

---

### POST /api/v1/loan/precheck

Runs a basic eligibility rule engine against the customer's profile.

**Request:**

```json
{
  "cid": "1234567890123",
  "requestedAmount": 200000
}
```

**Response:**

```json
{
  "cid": "1234567890123",
  "eligible": true,
  "maxAmount": 500000,
  "ruleVersion": "v1.0.0"
}
```

**Ineligible example:**

```json
{
  "cid": "1234567890123",
  "eligible": false,
  "maxAmount": 500000,
  "reason": "Requested amount exceeds pre-qualification limit",
  "ruleVersion": "v1.0.0"
}
```

**Loan eligibility rules (v1.0.0):**

| Condition | Result |
|-----------|--------|
| Age < 20 | Ineligible |
| Age > 65 | Ineligible |
| Age 20–29 | Max 100,000 THB |
| Age 30–49 | Max 500,000 THB |
| Age 50–65 | Max 300,000 THB |

## Project Structure

```
backend/
├── main.go              # Fiber app setup, CORS, route registration
├── handlers/
│   ├── identity.go      # POST /identity/verify
│   ├── leads.go         # POST /leads
│   └── loan.go          # POST /loan/precheck
├── models/
│   └── models.go        # Shared structs (CardData, Customer, Lead, ...)
├── store/
│   └── store.go         # Thread-safe in-memory store (swap for DB in production)
└── go.mod
```

## Notes

- The in-memory store in `store/store.go` resets on restart. Replace with PostgreSQL or another database for production.
- CORS is configured to allow requests from `localhost:5173` (Vue dev server) and `localhost:3000` (agent).
