# DIP Chip ID Card Integration — Developer Planning

## 1. Overview

This document describes the architecture, components, and development plan for integrating a DIP chip (smart card) ID card reader into a web-based system.

The solution uses a **local agent approach** due to browser security limitations.

---

## 2. Architecture

```text
[Vue Frontend]
   ↓ HTTP / WebSocket
[Local Agent (Node.js)]
   ↓ PC/SC
[Smart Card Reader]
   ↓
[DIP Chip ID Card]

[Vue] → [Spring Boot Backend] → [Database / Rule Engine]
```

---

## 3. Components

### 3.1 Frontend (Vue)

**Responsibilities**

* Trigger card read
* Listen to card events (WebSocket)
* Display card data
* Send data to backend

---

### 3.2 Local Agent (golang)

**Responsibilities**

* Detect smart card reader
* Handle card insertion/removal
* Send APDU commands
* Parse card data
* Expose API (REST + WebSocket)

Uses:

* pcsclite
* express

---

### 3.3 Backend (golang fiber)

**Responsibilities**

* Identity verification
* Store customer data
* Business logic (CRM / Loan)
* Rule engine integration

---

## 4. API Contracts

### 4.1 Agent API (localhost)

#### Health Check

```http
GET /health
```

Response:

```json
{
  "status": "UP",
  "readerConnected": true,
  "cardPresent": true
}
```

---

#### Read Card

```http
POST /card/read
```

Response:

```json
{
  "success": true,
  "data": {
    "cid": "1234567890123",
    "firstNameTH": "สมชาย",
    "lastNameTH": "ใจดี",
    "birthDate": "1990-01-01"
  }
}
```

---

#### Card Status

```http
GET /card/status
```

---

#### WebSocket

```text
ws://localhost:3000/ws
```

Events:

* `card_inserted`
* `card_data`
* `card_removed`

---

### 4.2 Backend API

#### Verify Identity

```http
POST /identity/verify
```

#### Create Lead

```http
POST /leads
```

#### Loan Precheck

```http
POST /loan/precheck
```

---

## 5. Development Phases

---

### Phase 1 — Local Agent MVP

**Goal:** Read CID from card

Tasks:

* Setup Node.js project
* Integrate pcsclite
* Detect reader
* Handle card insert/remove
* Implement `/card/read`

Deliverable:

* CLI + REST API working

---

### Phase 2 — Full Card Parsing

**Goal:** Extract full card data

Tasks:

* Implement APDU commands
* Parse:

  * CID
  * Name (TH/EN)
  * Birthdate
  * Address
* Convert encoding (TIS-620 → UTF-8)

Deliverable:

* Structured JSON response

---

### Phase 3 — Frontend Integration

**Goal:** Connect Vue to agent

Tasks:

* Create UI button: "Read Card"
* Call `POST /card/read`
* Display card data
* Handle loading / error states

---

### Phase 4 — Backend Integration

**Goal:** Connect to business system

Tasks:

* Send card data → backend
* Implement identity verification
* Store customer profile
* Link with CRM / Loan module

---

### Phase 5 — Real-time UX (WebSocket)

**Goal:** Auto-detect card

Tasks:

* Implement WebSocket in agent
* Emit events on card insert
* Vue listens and updates UI

---

### Phase 6 — Production Hardening

#### Agent

* Auto-start on OS boot
* Retry connection
* Error handling

#### Security

* Restrict to localhost
* Add API key
* Validate requests

#### Backend

* Audit logs
* Duplicate CID detection
* Fraud rules

---

## 6. Data Model (Standard)

```json
{
  "cid": "string",
  "firstNameTH": "string",
  "lastNameTH": "string",
  "firstNameEN": "string",
  "lastNameEN": "string",
  "birthDate": "YYYY-MM-DD",
  "gender": "M/F",
  "address": {
    "houseNo": "string",
    "district": "string",
    "province": "string"
  }
}
```

---

## 7. Error Handling

### Agent Errors

* No reader found
* Card not inserted
* APDU failure

### Frontend Handling

* Show clear error message
* Retry button

---

## 8. Risks & Constraints

| Risk                 | Description                       |
| -------------------- | --------------------------------- |
| Driver issues        | Reader may not be detected        |
| Browser limitation   | Cannot access smart card directly |
| Encoding issues      | Thai text parsing complexity      |
| Device compatibility | Different reader models           |

---

## 9. Non-Functional Requirements

* Response time < 2 seconds
* Secure local communication
* Cross-machine compatibility
* High availability of backend

---

## 10. Future Enhancements

* Read card photo
* Biometric integration
* Offline mode
* Desktop wrapper using Electron

---

## 11. Summary

**Recommended approach:**

* Vue → UI
* Node Agent → hardware
* Spring Boot → business logic

This ensures:

* Reliability
* Maintainability
* Scalability

---
