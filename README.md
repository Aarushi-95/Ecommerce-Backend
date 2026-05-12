# Production-Grade ECommerce Go Backend

This project is a high-performance, modular ECommerce backend system built with Go. It demonstrates enterprise-grade architectural patterns and engineering best practices.

## Features & Architectural Patterns

- **Clean Architecture**: Strict separation of concerns between Handlers, Services, Repositories, and Models.
- **Dependency Injection**: Powered by `Uber FX` for modularity and easy testing.
- **API-First Philosophy**: Integrated `oapi-codegen` for contract-driven development, ensuring consistency between OpenAPI specifications and generated server code.
- **Comprehensive Testing Suite**:
  - **Unit Tests**: Mock-driven testing for business logic (gomock).
  - **Integration Tests**: Database-aware testing using `testcontainers-go`.
  - **100% Logic Coverage**: Targeted goal for core service operations.
- **Generic Repository Pattern**: Standardized CRUD and advanced pagination across all domain entities.
- **Transaction Management**: Context-aware `TxManager` ensures ACID compliance for complex business flows.
- **Order State Machine**: A robust, extensible state pattern implementation for managing order lifecycles (Pending → Confirmed → Processing → Shipped → Delivered/Cancelled).
- **Cursor-based Pagination**: High-performance, stateful pagination using Base64-encoded JSON tokens and SQL window functions.
- **Filter Strategy Pattern**: Scalable, strategy-based system to dynamically build complex SQL `WHERE` clauses.
- **Authentication & Security**: 
  - JWT with dual-token (Access + Refresh) flow.
  - Bcrypt password hashing.
  - Role-Based Access Control (RBAC) middleware.
- **Structured Logging**: Environment-aware logging using `Uber Zap` (JSON in production, Console in development).
- **Database**: `GORM` with PostgreSQL, including automated migrations.
- **Caching**: Redis-backed cache abstraction with a mockable `Gateway` interface.
- **Standardized API Responses**: Consistent JSON envelope shape for all endpoints.
- **Error Handling**: Hierarchical `AppError` framework with automatic HTTP status code mapping.

## Technology Stack

- **Framework**: Gin (HTTP)
- **Database**: PostgreSQL (GORM)
- **Cache**: Redis
- **Dependency Injection**: Uber FX
- **Logging**: Uber Zap
- **Auth**: JWT (golang-jwt)
- **Testing**: gomock, Testcontainers (ready for integration)

## Project Structure

```text
.
├── cmd/api/main.go          # Application entry point
├── internal/
│   ├── app/                 # Application bootstrap and FX wiring
│   ├── common/              # Shared utilities (errors, filters, middleware, etc.)
│   ├── auth/                # Authentication domain
│   ├── users/               # User management domain
│   ├── categories/          # Product categories domain
│   ├── products/            # Product catalog domain
│   ├── inventory/           # Stock management domain
│   ├── cart/                # Shopping cart domain
│   ├── orders/              # Order & State Machine domain
│   └── payments/            # Payment processing domain
├── pkg/                     # Reusable library packages (database, cache, jwt)
└── .env.example             # Configuration template
```

## Getting Started

1.  **Clone the repository**.
2.  **Copy environment file**: `cp .env.example .env`.
3.  **Install dependencies**: `go mod download`.
4.  **Run the application**: `go run cmd/api/main.go`.

## API Endpoints

- **Auth**: `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`
- **Users**: `GET /users`, `GET /users/me`, `PUT /users/:id`, `DELETE /users/:id`
- **Products**: `GET /products`, `POST /products`, `PUT /products/:id`, `DELETE /products/:id`
- **Categories**: `GET /categories`, `GET /categories/tree`, `POST /categories`
- **Orders**: `POST /orders`, `GET /orders`, `GET /orders/:id`, `PUT /orders/:id/status`
- **Cart**: `GET /cart`, `POST /cart/items`, `DELETE /cart/items/:productId`
- **Payments**: `POST /payments/initiate`, `POST /payments/confirm`

---
Built with for High-Performance Engineering.
