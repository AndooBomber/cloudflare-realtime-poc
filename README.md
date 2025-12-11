# Cloudflare RealtimeKit PoC

Cloudflare RealtimeKitを使用したリアルタイムビデオ通話のPoC（Proof of Concept）アプリケーション。

## Architecture

```
┌────────────┐         ┌────────────┐
│  User A    │◄─ SFU ─►│  User B    │
│  (React)   │         │  (React)   │
└─────┬──────┘         └──────┬─────┘
      │                       │
      └───────────┬───────────┘
                  │
                  ▼
         ┌───────────────┐
         │   Go API      │
         └───────┬───────┘
                 │
                 ▼
         ┌───────────────┐
         │  Cloudflare   │
         │  RealtimeKit  │
         └───────────────┘
```

## Tech Stack

- **Frontend**: React + Vite + TypeScript
- **Backend**: Go
- **Realtime**: Cloudflare RealtimeKit

## Prerequisites

- Go 1.22+
- Node.js 20+
- Cloudflare account with RealtimeKit beta access
- RealtimeKit App ID and API Token

## Setup

### 1. Clone and configure

```bash
# Copy environment file
cp .env.example .env

# Edit .env with your credentials
# CLOUDFLARE_ACCOUNT_ID=xxx
# CLOUDFLARE_API_TOKEN=xxx
# CLOUDFLARE_APP_ID=xxx
```

### 2. Start Backend

```bash
cd backend
go mod tidy
go run main.go
```

Server will start on http://localhost:8080

### 3. Start Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend will start on http://localhost:3000

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | /api/meetings | Create a new meeting |
| GET | /api/meetings | List all meetings |
| GET | /api/meetings/:id | Get meeting details |
| POST | /api/meetings/:id/join | Join meeting and get token |
| GET | /health | Health check |

## Usage

1. Open http://localhost:3000
2. Create a new meeting or enter a meeting ID to join
3. Enter your name and click "Join Meeting"
4. Share the meeting ID with others to join

## Project Structure

```
.
├── backend/
│   ├── main.go              # Entry point
│   ├── handler/
│   │   └── meeting.go       # HTTP handlers
│   └── realtimekit/
│       └── client.go        # RealtimeKit API client
├── frontend/
│   ├── src/
│   │   ├── App.tsx          # Main app component
│   │   ├── api/
│   │   │   └── meetings.ts  # API client
│   │   └── components/
│   │       ├── Home.tsx     # Home page
│   │       └── VideoRoom.tsx # Video room
│   └── package.json
└── README.md
```
