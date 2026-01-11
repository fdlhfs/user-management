# CRUD User API

A CRUD (Create, Read, Update, Delete) application for user management, built with Go using Clean Architecture, Domain Driven Design (DDD), and Command Query Responsibility Segregation (CQRS) principles. Uses PostgreSQL as the database, with Docker for containerization.

## Features

- ✅ **CRUD Operations**: Create, List, Get by ID, Update, Delete user
- ✅ **Clean Architecture**: Separation of concerns with domain, service, adapter, usecase layers
- ✅ **DDD**: Domain entities and repository interfaces
- ✅ **CQRS**: Commands for write operations, Queries for read operations
- ✅ **Graceful Shutdown**: Signal handling for safe shutdown
- ✅ **Health Check**: Endpoint for application health monitoring
- ✅ **PostgreSQL**: Primary database with migrations
- ✅ **Docker**: Dockerfile for application, docker-compose for full stack
- ✅ **Password Hashing**: Passwords hashed with bcrypt for security

## Technologies

- **Go 1.24**: Programming language
- **PostgreSQL 15**: Database
- **pgx/v5**: PostgreSQL driver
- **Chi Router**: HTTP router
- **Docker & Docker Compose**: Containerization
- **bcrypt**: Password hashing

## Project Structure

```
crud-user/
├── cmd/api/                 # Application entry point
├── internal/
│   ├── adapter/             # Adapter layer (HTTP, Persistence)
│   ├── domain/user/         # Domain entities & interfaces
│   ├── service/             # Business logic
│   └── usecase/             # Commands & Queries
├── migrations/              # Database migrations
├── pkg/db/                  # Database connection
├── Dockerfile               # Docker image for app
├── docker-compose.yml       # Full stack with PostgreSQL
└── README.md
```

## Requirements

- Docker & Docker Compose
- Go 1.24+ (for local development)

## How to Run

### 1. Clone Repository
```bash
git clone <repository-url>
cd crud-user
```

### 2. Run with Docker Compose
```bash
docker compose up --build
```
- Application will run on `http://localhost:8080`
- PostgreSQL on `localhost:5432` (inside container)

### 3. Verify
- Health Check: `curl http://localhost:8080/health`
- If OK, proceed to API testing

### 4. Local Development (Optional)
```bash
# Install dependencies
go mod tidy

# Setup local PostgreSQL or use Docker
# Set environment variables
export DB_HOST=localhost
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=userdb
export DB_PORT=5432

# Run application
go run cmd/api/main.go
```

## API Endpoints

Base URL: `http://localhost:8080`

### Health Check
- **GET** `/health`
- Response: `{"status":"ok"}`

### User Management
- **POST** `/users` - Create user
- **GET** `/users` - List all users
- **GET** `/users/{id}` - Get user by ID
- **PUT** `/users/{id}` - Update user
- **DELETE** `/users/{id}` - Delete user

## API Testing

### For Linux/Mac (Bash)
Use `curl` commands:

#### 1. Create User
```bash
curl -X POST "http://localhost:8080/users" \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"password123"}'
```

#### 2. List Users
```bash
curl -X GET "http://localhost:8080/users"
```

#### 3. Get User by ID
```bash
curl -X GET "http://localhost:8080/users/1"
```

#### 4. Update User
```bash
curl -X PUT "http://localhost:8080/users/1" \
  -H "Content-Type: application/json" \
  -d '{"name":"John Updated","email":"john.updated@example.com"}'
```

#### 5. Delete User
```bash
curl -X DELETE "http://localhost:8080/users/1"
```

### For Windows (PowerShell)
Use `Invoke-RestMethod`:

#### 1. Create User
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/users" `
  -Method POST `
  -Body '{"name":"John Doe","email":"john@example.com","password":"password123"}' `
  -ContentType "application/json"
```

#### 2. List Users
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/users" -Method GET
```

#### 3. Get User by ID
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/users/1" -Method GET
```

#### 4. Update User
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/users/1" `
  -Method PUT `
  -Body '{"name":"John Updated","email":"john.updated@example.com"}' `
  -ContentType "application/json"
```

#### 5. Delete User
```powershell
Invoke-RestMethod -Uri "http://localhost:8080/users/1" -Method DELETE
```

## Database Schema

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);
```

## Environment Variables

| Variable     | Default     | Description          |
|--------------|-------------|----------------------|
| DB_HOST      | localhost   | PostgreSQL host      |
| DB_PORT      | 5432        | PostgreSQL port      |
| DB_USER      | postgres    | Database user        |
| DB_PASSWORD  | postgres    | Database password    |
| DB_NAME      | userdb      | Database name        |

## Development Notes

- Passwords are hashed with bcrypt and not returned in API responses
- Graceful shutdown handles SIGINT/SIGTERM signals
- Migrations run automatically when PostgreSQL container starts
- Clean Architecture separates concerns for maintainability

## Troubleshooting

- **Connection refused**: Ensure `docker compose up` is running
- **User not found**: Ensure user is created and ID is correct
- **Build error**: Run `docker system prune -a` to clear cache

---

Created by Fadillah Fajrisani.