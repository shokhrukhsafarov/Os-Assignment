# OS Project — Real Estate Platform

University assignment for the Operating Systems course.

## Overview

A real estate listing platform with a Go REST API backend and a C TCP server demonstrating OS-level socket programming concepts.

## Tech Stack

- **Go** — REST API (Gin framework)
- **C** — TCP socket server
- **PostgreSQL** — database
- **MinIO** — object storage for images
- **Docker** — containerization

## Project Structure

```
.
├── c_server.c              # C TCP server (socket programming demo)
├── cmd/main.go             # Go app entry point
├── api/                    # HTTP routes and handlers
├── storage/postgresql/     # Database layer
├── models/                 # Data models
├── migrations/             # SQL migrations
├── config/                 # App configuration
└── pkg/                    # Logger and helpers
```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/register` | Register a new user |
| POST | `/login` | Login |
| POST | `/post` | Create a listing |
| GET | `/post/:id` | Get listing by ID |
| POST | `/post/get-list` | List posts with filters |
| PUT | `/post/:id` | Update a listing |
| PUT | `/post/status/:id` | Update post status |
| DELETE | `/post/:id` | Delete a listing |
| POST | `/upload` | Upload image |

## Running

### With Docker

```bash
docker-compose up --build
```

### Locally

1. Start PostgreSQL and MinIO (or use Docker for just the dependencies)
2. Run migrations:
```bash
make migration-up
```
3. Start the server:
```bash
make run
```

### C TCP Server

```bash
gcc c_server.c -o c_server
./c_server
# Listens on port 9090
```

## Database Schema

- **users** — `id`, `email`, `fullname`, `password`, `address`, `type` (Client / Owner / Sys_admin)
- **posts** — `id`, `real_estate_type` (Land / House / Apartment), `service_type` (Rent / Sell), `title`, `description`, `region`, `address`, `area`, `price`, `images`, `status`
