# DIP Chip Agent

Local agent that interfaces with a PC/SC smart card reader to read Thai National ID cards (DIP chip). Exposes a REST API and WebSocket for the frontend to consume.

## Requirements

- Go 1.22+
- PC/SC middleware
  - macOS: built-in (`PCSC.framework`)
  - Linux: `sudo apt install libpcsclite-dev pcscd`
  - Windows: built-in (WinSCard)
- A compatible smart card reader

## Setup

```bash
go mod tidy
```

## Run

```bash
go run .
```

Starts on `http://127.0.0.1:3000` (localhost only).

Set a custom port with the `PORT` environment variable:

```bash
PORT=4000 go run .
```

## Build

```bash
go build -o dip-chip-agent .
./dip-chip-agent
```

## API

### GET /health

Returns agent and reader status.

```json
{
  "status": "UP",
  "readerConnected": true,
  "cardPresent": true
}
```

---

### GET /card/status

Returns current reader and card state.

```json
{
  "readerConnected": true,
  "cardPresent": false
}
```

---

### POST /card/read

Reads all personal data from the inserted card.

**Success response:**

```json
{
  "success": true,
  "data": {
    "cid": "1234567890123",
    "firstNameTH": "สมชาย",
    "lastNameTH": "ใจดี",
    "firstNameEN": "Somchai",
    "lastNameEN": "Jaidee",
    "birthDate": "1990-01-15",
    "gender": "M",
    "issueDate": "2020-03-01",
    "expireDate": "2030-03-01",
    "address": "123 ถนนสุขุมวิท แขวงคลองเตย เขตคลองเตย กรุงเทพมหานคร"
  }
}
```

**Error response:**

```json
{
  "success": false,
  "error": "no card present"
}
```

---

### WS /ws

WebSocket endpoint. Connect with `ws://localhost:3000/ws`.

**Events emitted by the agent:**

| Event | Payload | Description |
|-------|---------|-------------|
| `card_inserted` | `null` | Card placed on reader |
| `card_data` | card data object | Personal data read successfully |
| `card_removed` | `null` | Card removed from reader |
| `card_error` | `{ "error": "..." }` | Read failed |

**Example message:**

```json
{ "event": "card_data", "data": { "cid": "1234567890123", ... } }
```

## Project Structure

```
agent/
├── main.go           # HTTP server, routing, localhost middleware
├── reader/
│   └── reader.go     # PC/SC monitoring and card read logic
├── apdu/
│   └── apdu.go       # APDU commands and Thai DIP chip field offsets
├── tis620/
│   └── tis620.go     # TIS-620 to UTF-8 conversion
├── ws/
│   └── hub.go        # WebSocket broadcast hub
└── go.mod
```
