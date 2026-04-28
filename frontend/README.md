# DIP Chip Frontend

Vue 3 web app for reading Thai National ID cards via the local agent. Displays card data and provides buttons to trigger backend actions (identity verification, lead creation, loan pre-check).

## Requirements

- Node.js 18+
- Local agent running on `http://localhost:3000`
- Backend running on `http://localhost:8080`

## Setup

```bash
npm install
```

## Run (development)

```bash
npm run dev
```

Opens at `http://localhost:5173`.

Backend API calls (`/api/*`) are proxied to `http://localhost:8080` via the Vite dev server — no CORS issues during development.

## Build (production)

```bash
npm run build
```

Output goes to `dist/`. Serve it with any static file server, nginx, or Caddy. Make sure the production server also proxies `/api/*` to the backend.

## Features

- **Status bar** — shows live connection state of the agent, reader, and card
- **Read Card button** — manually triggers `POST /card/read` on the agent
- **Auto-read** — card data appears automatically when a card is inserted (via WebSocket)
- **Card data table** — displays CID, Thai/English name, birth date, gender, address, issue/expire dates
- **Backend actions** — buttons to call identity verify, create lead, and loan precheck on the backend
- **Error handling** — inline error message with a Retry button
- **WebSocket reconnect** — automatically reconnects if the agent restarts

## Project Structure

```
frontend/
├── index.html
├── vite.config.js
├── package.json
└── src/
    ├── main.js
    ├── App.vue
    ├── components/
    │   └── CardReader.vue      # Main UI component
    └── composables/
        └── useCardReader.js    # WebSocket, health polling, card read logic
```

## Component Overview

### `useCardReader.js` (composable)

| Export | Type | Description |
|--------|------|-------------|
| `cardData` | `Ref` | Parsed card data object, or `null` |
| `loading` | `Ref<boolean>` | True while a read is in progress |
| `error` | `Ref<string\|null>` | Last error message |
| `agentStatus` | `Ref` | `{ readerConnected, cardPresent }` from `/health` |
| `wsConnected` | `Ref<boolean>` | WebSocket connection state |
| `readCard()` | `function` | Manually trigger `POST /card/read` |

### `CardReader.vue`

Consumes `useCardReader` and renders the full card reading UI. Calls the backend via relative `/api/v1/*` paths (proxied by Vite in dev, by the web server in production).

## Environment

| Variable | Default | Description |
|----------|---------|-------------|
| `VITE_AGENT_BASE` | `http://localhost:3000` | Agent base URL (set in `.env` if needed) |

> The agent URL is currently hardcoded in `useCardReader.js`. Extract it to a `.env` file for multi-environment deployments.
