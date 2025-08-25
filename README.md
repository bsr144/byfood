 # Library CRUD API

A full-stack Book Library CRUD application with Go Fiber backend and PostgreSQL database.

## Features

- **RESTful API** with comprehensive CRUD operations for books
- **Clean Architecture** with separation of concerns
- **PostgreSQL** database with GORM ORM
- **Validation** using go-playground/validator
- **Structured Logging** with Zap
- **Docker** support for easy deployment
- **Swagger** API documentation
- **Comprehensive Testing** setup

## Tech Stack

- **Backend**: Go 1.22, Fiber, GORM
- **Database**: PostgreSQL
- **Validation**: go-playground/validator
- **Logging**: Zap
- **Documentation**: Swagger/OpenAPI
- **Containerization**: Docker & Docker Compose

## Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- Make (optional)

### Running with Docker Compose

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd byfood
   ```

2. **Start the application**
   ```bash
   make docker-run
   # or
   docker-compose up --build
   ```

3. **Run migrations and seed data**
   ```bash
   make migrate-up
   make seed
   ```

4. **Access the application**
   - API: http://localhost:8080
   - Swagger Docs: http://localhost:8081
   - Health Check: http://localhost:8080/healthz

### Running Locally

1. **Set up environment**
   ```bash
   cp .env.example .env
   # Edit .env with your database settings
   ```

2. **Start PostgreSQL**
   ```bash
   docker-compose up db -d
   ```

3. **Run migrations**
   ```bash
   make migrate-up
   ```

4. **Start the application**
   ```bash
   make dev
   ```

## API Endpoints

### Books

- `GET /api/v1/books` - List all books (with pagination and search)
- `POST /api/v1/books` - Create a new book
- `GET /api/v1/books/:id` - Get a specific book
- `PUT /api/v1/books/:id` - Update a book
- `DELETE /api/v1/books/:id` - Delete a book

### Query Parameters

- `q` - Search in title and author
- `page` - Page number (default: 1)
- `page_size` - Items per page (default: 10, max: 100)
- `sort` - Sort field (title, author, year, created_at, with - prefix for desc)

### Health Check

- `GET /healthz` - Application health status

## Project Structure
├── cmd/
│ └── server/
│ └── main.go
├── internal/
│ ├── books/
│ │ ├── dto/
│ │ ├── model/
│ │ ├── repository/
│ │ └── usecase/
│ ├── config/
│ ├── db/
│ ├── errors/
│ ├── http/
│ ├── log/
│ └── validation/
├── migrations/
├── docs/
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── README.md


## Development

### Running Tests

```bash
make test
```

### Building

```bash
make build
```

### Database Operations

```bash
# Run migrations
make migrate-up

# Rollback migrations
make migrate-down

# Seed data
make seed
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `HOST` | Server host | `0.0.0.0` |
| `DB_HOST` | Database host | `localhost` |
| `DB_PORT` | Database port | `5432` |
| `DB_USER` | Database user | `library_user` |
| `DB_PASSWORD` | Database password | `library_password` |
| `DB_NAME` | Database name | `library_db` |
| `DB_SSL_MODE` | Database SSL mode | `disable` |
| `LOG_LEVEL` | Log level | `info` |
| `CORS_ORIGINS` | CORS origins | `http://localhost:3000` |
| `API_PREFIX` | API prefix | `/api/v1` |

## API Documentation

The API documentation is available via Swagger UI at:
- http://localhost:8081 (when running with Docker Compose)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.