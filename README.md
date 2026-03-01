# Book Apps Service

A RESTful API service for managing books, built with Go, Echo, PostgreSQL, and Redis.

## Architecture

```
book-apps/
├── cmd/
│   └── app/
│       └── main.go           # Application entry point
├── infrastructure/
│   ├── database/
│   │   └── postgres.go       # PostgreSQL connection
│   └── cache/
│       └── redis.go          # Redis connection
├── internal/
│   ├── app/
│   │   ├── app.go            # Application initialization
│   │   └── http/
│   │       ├── controller/   # HTTP handlers
│   │       ├── middleware/   # HTTP middleware
│   │       └── route/        # Route definitions
│   ├── config/
│   │   └── config.go         # Configuration
│   ├── domain/               # Domain models and interfaces
│   ├── repository/           # Data access layer
│   └── usecase/              # Business logic
└── utils/                    # Utility functions
```

## API Endpoints

### Health Check
- `GET /ping` - Health check endpoint

### Echo
- `POST /echo` - Echo back the message sent in request body

### Authentication
- `POST /auth/register` - Register a new user
- `POST /auth/token` - Login and get JWT token
- `GET /auth/profile` - Get current user profile (protected)

### Books
- `GET /books` - Get all books (with pagination and search)
- `GET /books/:id` - Get a book by ID
- `POST /books` - Create a new book (protected)
- `PUT /books/:id` - Update a book (protected)
- `DELETE /books/:id` - Delete a book (protected)

## Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| PORT | Server port | 8080 |
| LOG_LEVEL | Log level (info/debug) | info |
| DB_HOST | PostgreSQL host | localhost |
| DB_PORT | PostgreSQL port | 5432 |
| DB_USER | PostgreSQL user | postgres |
| DB_PASSWORD | PostgreSQL password | postgres |
| DB_NAME | PostgreSQL database | bookdb |
| DB_SSLMODE | PostgreSQL SSL mode | disable |
| REDIS_HOST | Redis host | localhost |
| REDIS_PORT | Redis port | 6379 |
| REDIS_PASSWORD | Redis password | (empty) |
| REDIS_DB | Redis database | 0 |
| JWT_SECRET | JWT signing secret | your-secret-key |
| JWT_EXPIRY_HOURS | JWT expiry in hours | 24 |

## Running the Application

### Prerequisites
- Go 1.24+
- PostgreSQL
- Redis (optional)

### Setup

1. Create PostgreSQL database:
```sql
CREATE DATABASE bookdb;
```

2. Set environment variables or use defaults

3. Run the application:
```bash
cd book-apps
go mod tidy
go run cmd/app/main.go
```

## API Examples

### Ping
```bash
curl http://localhost:8080/ping
```

### Echo
```bash
curl -X POST http://localhost:8080/echo \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello, World!"}'
```

### Register User
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username": "john", "password": "secret123", "email": "john@example.com"}'
```

### Login
```bash
curl -X POST http://localhost:8080/auth/token \
  -H "Content-Type: application/json" \
  -d '{"username": "john", "password": "secret123"}'
```

### Create Book (Protected)
```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"title": "The Go Programming Language", "author": "Alan Donovan", "isbn": "9780134190440", "year": 2015}'
```

### Get All Books with Pagination
```bash
curl "http://localhost:8080/books?page=1&limit=10"
```

### Search Books by Author
```bash
curl "http://localhost:8080/books?author=Donovan"
```

### Get Book by ID
```bash
curl http://localhost:8080/books/1
```

### Update Book (Protected)
```bash
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"title": "Updated Title"}'
```

### Delete Book (Protected)
```bash
curl -X DELETE http://localhost:8080/books/1 \
  -H "Authorization: Bearer <token>"
```
