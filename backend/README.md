# TeamPulse SaaS Backend - Multi-Tenant Application

A robust, scalable multi-tenant SaaS backend built with Go, Gin, PostgreSQL, and Redis.

## Features

- 🔐 **User Authentication**: Registration, login, logout with JWT tokens
- 🏢 **Multi-Tenancy**: Tenant isolation and management
- 📦 **Caching**: Redis for session management and caching
- 🛡️ **Security**: Password hashing, JWT validation, CORS protection
- 📊 **Database**: PostgreSQL with migrations
- 🚀 **Performance**: Connection pooling and optimized queries
- 📝 **Validation**: Request validation with detailed error messages
- 🔄 **Session Management**: Redis-based session storage

## Tech Stack

- **Backend**: Go 1.24+ with Gin framework
- **Database**: PostgreSQL 17+
- **Cache**: Redis 7+
- **Authentication**: JWT tokens
- **Validation**: go-playground/validator
- **Migrations**: golang-migrate

## Quick Start

### 1. Clone and Setup

```bash
git clone <repository-url>
cd saas-backend
cp .env.example .env
```

### 2. Start Dependencies

```bash
# Start PostgreSQL and Redis
make docker-up

# Or manually with Docker Compose
docker-compose up -d
```

### 3. Install Dependencies

```bash
make deps
```

### 4. Run Migrations

```bash
# Update DATABASE_URL in .env first
make migrate-up
```

### 5. Start the Server

```bash
make run
# Or for development with hot reload
make dev
```

The server will start on `http://localhost:8080`

## API Endpoints

### Authentication

#### Register User
```http
POST /api/v1/auth/register
Content-Type: application/json

{
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com",
    "password": "securepassword123"
}
```

#### Login User
```http
POST /api/v1/auth/login
Content-Type: application/json

{
    "email": "john@example.com",
    "password": "securepassword123"
}
```

#### Logout User
```http
POST /api/v1/auth/logout
Authorization: Bearer <access_token>
```

### Protected Routes

#### Get Profile
```http
GET /api/v1/profile
Authorization: Bearer <access_token>
```

### Health Check
```http
GET /health
```

## Environment Variables

```env
ENVIRONMENT=development
PORT=8080
DATABASE_URL=postgres://saasuser:saaspassword@localhost:5432/saasdb?sslmode=disable
REDIS_URL=redis://localhost:6379
JWT_SECRET=your-super-secret-jwt-key-change-this-in-production
```

## Development

### Available Commands

```bash
make build       # Build the application
make run         # Run the application
make dev         # Run with hot reload (requires air)
make test        # Run tests
make fmt         # Format code
make lint        # Lint code (requires golangci-lint)
make clean       # Clean build artifacts
make docker-up   # Start Docker services
make docker-down # Stop Docker services
make migrate-up  # Run migrations up
make migrate-down # Run migrations down
```

### Project Structure

```
saas-backend/
├── cmd/api/           # Application entry point
├── internal/          # Private application code
│   ├── config/        # Configuration
│   ├── models/        # Data models
│   ├── handlers/      # HTTP handlers
│   ├── services/      # Business logic
│   ├── repositories/  # Data access layer
│   ├── middleware/    # HTTP middleware
│   ├── database/      # Database connections and migrations
│   ├── utils/         # Utility functions
│   └── routes/        # Route definitions
├── pkg/               # Public packages
├── scripts/           # Build and deployment scripts
├── tests/             # Test files
└── deployments/       # Deployment configurations
```

## Testing with Postman

1. Import the provided Postman collection from `tests/postman/`
2. Set up environment variables:
   - `base_url`: `http://localhost:8080`
   - `access_token`: (will be set automatically after login)

### Test Flow

1. **Health Check**: Verify the API is running
2. **Register**: Create a new user account
3. **Login**: Authenticate and get tokens
4. **Profile**: Access protected endpoint
5. **Logout**: End the session

## Production Considerations

### Security
- Change the JWT secret in production
- Use HTTPS only
- Implement rate limiting
- Add API key authentication for service-to-service calls
- Enable database connection encryption

### Monitoring
- Add structured logging
- Implement metrics collection (Prometheus)
- Set up health checks
- Add distributed tracing

### Scaling
- Use database connection pooling
- Implement horizontal scaling
- Add load balancing
- Use CDN for static assets

### Deployment
- Use Docker containers
- Implement CI/CD pipelines
- Add automated testing
- Use infrastructure as code (Terraform)

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

This project is licensed under the MIT License.