# Minecraft Server Hosting Backend

A robust Go-based backend service for a Minecraft server hosting platform. This service provides authentication, container management, payment processing, and monitoring capabilities for hosting and managing Minecraft servers.

## Table of Contents

- [Overview](#overview)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Setup & Installation](#setup--installation)
- [Configuration](#configuration)
- [Running the Application](#running-the-application)
- [API Endpoints](#api-endpoints)
- [Database](#database)
- [Architecture](#architecture)

## Overview

This backend service powers a Minecraft server hosting platform that allows users to:
- Register and authenticate via multiple OAuth providers (Google, Discord, LINE)
- Create, manage, and monitor Minecraft server containers
- Handle payment processing
- Monitor container performance and resource usage
- Control and manage hosted servers

## Tech Stack

- **Language**: Go 1.24+
- **Web Framework**: [Gin](https://github.com/gin-gonic/gin)
- **RPC Framework**: gRPC + Protocol Buffers
- **Database**: PostgreSQL
- **Authentication**: JWT + OAuth2 (Google, Discord, LINE)
- **Containerization**: Docker & Docker Compose

### Key Dependencies

- `github.com/gin-gonic/gin` - HTTP framework
- `github.com/golang-jwt/jwt/v5` - JWT token handling
- `github.com/lib/pq` - PostgreSQL driver
- `golang.org/x/oauth2` - OAuth2 integration
- `github.com/grpc-ecosystem/grpc-gateway` - gRPC to REST gateway
- `google.golang.org/grpc` - gRPC framework

## Project Structure

```
backend/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── go.sum                  # Go dependencies
├── controller/             # API endpoint handlers
│   ├── auth/              # Authentication handlers (OAuth, JWT)
│   ├── container/         # Container management
│   │   ├── controlBoard/  # Control board operations
│   │   ├── manage/        # Container lifecycle management
│   │   └── monitor/       # Container monitoring
│   └── payment/           # Payment processing
├── database/              # Database initialization & queries
│   ├── db.go             # Database connection setup
│   └── tables.go         # Database schema definitions
│   
├── pkg/                   # Utility packages
│   ├── apiHandler.go     # Common API response handlers
│   ├── environment.go    # Environment variable loading
│   ├── grpc.go           # gRPC configuration
│   ├── helper.go         # Helper functions
│   └── portHandler.go    # Port management utilities
├── proto/                 # Protocol Buffer files
│   ├── hoster.pb.go      # Generated pb file
│   └── hoster_grpc.pb.go # Generated gRPC file

containerHost/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── auth/                   # Authentication handlers
│   ├── db.go              # Authentication database queries
│   ├── handler.go         # Auth endpoint handlers
│   ├── other.go           # Additional auth logic
│   └── type.go            # Auth data types
├── controllers/           # gRPC and API handlers
│   ├── manage/            # Container management
│   │   ├── grpcHandler.go # gRPC management handlers
│   │   ├── handler.go     # REST API handlers
│   │   ├── service.go     # Business logic
│   │   └── type.go        # Data types
│   └── monitor/           # Container monitoring
│       ├── grpcHandler.go # gRPC monitoring handlers
│       ├── handler.go     # REST API handlers
│       ├── middleware.go  # Request middleware
│       ├── service.go     # Business logic
│       └── type.go        # Data types
├── database/              # Database initialization & queries
│   ├── db.go             # Database connection setup
│   └── tables.go         # Database schema definitions
├── pkg/                   # Utility packages
│   ├── apiHandler.go     # Common API response handlers
│   ├── environment.go    # Environment variable loading
│   ├── grpc.go           # gRPC configuration
│   ├── helper.go         # Helper functions
│   └── portHandler.go    # Port management utilities
├── proto/                 # Protocol Buffer files
│   ├── hoster.pb.go      # Generated pb file
│   └── hoster_grpc.pb.go # Generated gRPC file
```

proto/ #Project protocol file
gen_proto.sh #Gen Protocol Buffer files to backend and containerHost directory

## Prerequisites

- **Go 1.24+** - [Install Go](https://golang.org/doc/install)
- **PostgreSQL 12+** - Database server
- **Docker & Docker Compose** (optional) - For containerized setup
- **Git** - Version control

## Setup & Installation

### 1. Clone the Repository

```bash
git clone <repository-url>
cd backend
```

### 2. Install Dependencies

```bash
go mod download
go mod tidy
```

### 3. Environment Setup

Create a `.env` file in the backend directory based on the environment variables required:

```bash
# Server Configuration
PORT=8080
HOST=http://localhost:8080
ORIGIN=http://localhost:3000

# Database Configuration
DATABASE_URL=postgres://postgres:admin@localhost:5432/your_db_name
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_db_username
DB_PASSWORD=your_db_password
DB_NAME=your_db_name

# OAuth Configuration
OAUTH2_CLIENT_ID_GOOGLE=your_google_client_id
OAUTH2_CLIENT_SECRET_GOOGLE=your_google_client_secret

OAUTH2_CLIENT_ID_DISCORD=your_discord_client_id
OAUTH2_CLIENT_SECRET_DISCORD=your_discord_client_secret

OAUTH2_CLIENT_ID_LINE=your_line_client_id
OAUTH2_CLIENT_SECRET_LINE=your_line_client_secret

OAUTHSTATE_STRING=your_oauth_state_string

# JWT Configuration
JWT_SECRET=your_jwt_secret_key

# Development
DEVELOPMENT=true
```

### 4. Start PostgreSQL Database

**Option A: Using Docker Compose**

```bash
# From project root
docker-compose up -d postgresDB postgres_admin
```

**Option B: Local PostgreSQL**

Ensure PostgreSQL is running on port 5432 with the credentials specified in `.env`

### 5. Initialize Database

The application automatically initializes the database on startup via `database.InitDB()`. The schema is defined in [database/tables.go](database/tables.go).

To manually restore from dump:

```bash
psql -U postgres -h localhost -d your_db_name < database/dump.sql
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | 8080 |
| `HOST` | Server host URL | http://localhost:8080 |
| `ORIGIN` | CORS origin | http://localhost:3000 |
| `DATABASE_URL` | PostgreSQL connection string | - |
| `JWT_SECRET` | JWT signing secret | - |
| `OAUTH2_CLIENT_ID_*` | OAuth provider client IDs | - |
| `OAUTH2_CLIENT_SECRET_*` | OAuth provider secrets | - |
| `DEVELOPMENT` | Development mode flag | false |

### CORS Configuration

The application is configured with CORS middleware supporting:
- All HTTP methods (GET, POST, PUT, PATCH, DELETE)
- Custom headers (Authorization, Content-Type, Accept, Origin)
- Credentials support
- Preflight request handling

## Running the Application

### Development Mode

**With `go run`:**

```bash
go run .
```

**With hot reload (using [air](https://github.com/cosmtrek/air)):**

```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run with hot reload
air
```

### Production Mode

**Build executable:**

```bash
go build -o minecraft-backend .
```

**Run executable:**

```bash
./minecraft-backend
# or on Windows:
minecraft-backend.exe
```

### Docker Container

```bash
docker-compose up -d
```

## API Endpoints

### Authentication (`/auth`)
- `POST /auth/google/login` - Google OAuth login
- `GET /auth/google/callback` - Google OAuth callback
- `POST /auth/discord/login` - Discord OAuth login
- `GET /auth/discord/callback` - Discord OAuth callback
- `POST /auth/line/login` - LINE OAuth login
- `GET /auth/line/callback` - LINE OAuth callback

### Container Management (`/container`)
- **Control Board** (`/container/board`)
  - Server and container control operations

- **Manage** (`/container/manage`)
  - CRUD operations for server containers
  - Lifecycle management (create, start, stop, delete)

- **Monitor** (`/container/monitor`)
  - Performance metrics
  - Resource usage monitoring
  - Real-time status updates

### Payment (`/payment`)
- `POST /payment/process` - Process payments
- `GET /payment/status/:id` - Check payment status
- `POST /payment/webhook` - Payment webhook handler

## Database

### PostgreSQL Setup

The application uses PostgreSQL for data persistence. Tables are automatically created on initialization.

**pgAdmin4 Web Interface:**
- URL: `http://localhost:5050`
- Email: admin@admin.com
- Password: admin

**Table Structure:**

Database initialization is handled by `database.InitDB()` which creates all necessary tables.

## Architecture

### System Design

```
┌─────────────────────────────────────────────────────────────┐
│                    React Frontend (Port 3000)               │
└──────────────────────────┬──────────────────────────────────┘
                           │ HTTP/REST
┌──────────────────────────▼──────────────────────────────────┐
│              Gin Backend Server (Port 8080)                 │
├───────────────┬──────────────────────┬──────────────────────┤
│   Auth Layer  │  Container Manager   │   Payment Service    │
│  - OAuth2     │  - Control Board     │   - Payment Process  │
│  - JWT        │  - Manage Servers    │   - Webhooks         │
│  - Sessions   │  - Monitor Resources │                      │
├───────────────┴──────────────────────┴──────────────────────┤
│              gRPC Service (Container Host)                  │
│              communicate with containerHost service         │
└───────────────┬──────────────────────┬──────────────────────┘
                │                      │
┌───────────────▼──────┐   ┌───────────▼─────────────────┐
│   PostgreSQL DB      │   │   Container Host Service    │
│   (Port 5432)        │   │   (gRPC Communication)      │
└──────────────────────┘   └─────────────────────────────┘
```

### gRPC Communication

The backend communicates with the `containerHost` service via gRPC for container operations. Protocol definitions are in [proto/hoster.proto](../proto/hoster.proto).
