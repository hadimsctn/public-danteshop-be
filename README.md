# DanteShop Backend (danteshop-be)

DanteShop Backend is a robust, production-ready, and high-performance REST API built with **Go** (Golang). It powers an e-commerce platform by integrating with PostgreSQL, Firebase Authentication, Pancake POS, and automated bank transfer webhooks (SePay). 

The project follows a clean **Layered Architecture** (Controller/Handler -> Service -> Repository) and includes custom implementations for JWT verification and external service syncs.

---

## 🚀 Key Features

- **Layered Clean Architecture**: Structured directory separation ensuring a strict separation of concerns, high testability, and maintainable code.
- **Firebase Authentication (Local Validation)**: Custom JWT verification middleware that directly fetches, caches, and parses Google's public certificates, avoiding remote API roundtrips for each request.
- **Role-Based Access Control (RBAC)**: Fine-grained access control on routes (Client vs. Admin roles) with custom Go middlewares.
- **Pancake POS Sync Integration**: Automates real-time or triggered stock inventory synchronization with Pancake POS for e-commerce catalog consistency.
- **SePay Payment Webhook**: Automated bank transfer verification by processing webhooks, parsing order reference codes (e.g., `ORD-XXXXXX`), and updating payment statuses.
- **PostgreSQL Persistence**: Managed via **GORM** (Go ORM) featuring auto-migrations, index optimization, and transactional safety.
- **Docker-Ready**: Comes with a pre-configured `docker-compose.yml` for local database setup.

---

## 📂 Project Directory Structure

```text
public-danteshop-be/
├── component/
│   ├── handlers/       # Controllers: Parse requests, handle responses using Fiber context
│   ├── models/         # GORM database schemas and structural definitions
│   ├── repositories/   # Data Access Layer: Custom GORM database queries
│   └── services/       # Core Business Logic: Coordinate actions between handlers & repos
├── internal/
│   └── db.go           # Database initialization and GORM logger setup
├── middleware/
│   └── auth.go         # Firebase JWT validation & Role-based authentication
├── migrations/
│   ├── danteshop.sql   # PostgreSQL Database schema dump
│   └── db_design.md    # DB Design and relationships documentation
├── server/
│   ├── base.go         # API Server initialization, DI configuration, and startup
│   ├── command.go      # Custom command CLI utility
│   └── route.go        # HTTP Routing definition (Public vs. Protected paths)
├── utils/
│   └── config.go       # System configuration loader from environment variables
├── docker-compose.yml  # Local PostgreSQL container orchestration
├── dump_db.bat         # Windows script to generate PostgreSQL schema dumps
├── go.mod              # Go Module metadata
├── go.sum              # Go Module checksums
└── main.go             # Entrypoint: Bootstraps the command parser and server
```

---

## 🛠️ Tech Stack & Dependencies

- **Programming Language**: Go 1.21+
- **HTTP Web Framework**: [Fiber v2](https://github.com/gofiber/fiber) (High performance Express-like framework)
- **Database ORM**: [GORM](https://gorm.io/)
- **Database Driver**: [pgx (PostgreSQL)](https://github.com/jackc/pgx)
- **Authentication**: Custom Firebase Token verification via JWT [golang-jwt/jwt](https://github.com/golang-jwt/jwt)
- **Configuration**: [godotenv](https://github.com/joho/godotenv)
- **Containerization**: Docker & Docker Compose

---

## 🔧 Installation & Setup

### 1. Prerequisites
- **Go**: Version 1.21 or higher installed.
- **Docker**: For running PostgreSQL locally.
- **Database**: PostgreSQL 15+ (if running bare-metal).

### 2. Clone and Setup Environment File
Create a `.env` file in the root folder using the template provided:
```bash
cp .env.example .env
```
Adjust the database credentials and integration keys inside the `.env` file.

### 3. Spin up PostgreSQL via Docker
Run the following command to spin up the local PostgreSQL database:
```bash
docker compose up -d
```
This starts a PostgreSQL instance on port `5432` with the database `danteshop`.

### 4. Run the Server
Restore dependencies and start the backend application:
```bash
go run main.go
```
The server will bind to the configured port (default is `:8080`).

---

## 🛡️ Authentication & Security Implementation

A notable highlight of the project is the custom Firebase JWT verification middleware located in `middleware/auth.go`. Instead of invoking remote APIs to check tokens, it:
1. Lazily fetches Google's public certificates (`x509`) from the official endpoints.
2. Caches public keys in memory with an expiration tracker corresponding to HTTP Cache-Control headers (`FirebaseKeyManager` with thread-safe read/write mutexes).
3. Parses, verifies, and extracts user identifiers (`UID`) and custom claims (e.g. `role: admin`) directly on the server, ensuring sub-millisecond authentication times.

---

## 🔀 API Endpoint Summary

### Public Client Endpoints
- `GET /api/products` - Retrieve list of products.
- `GET /api/products/:id` - Retrieve product details.
- `GET /api/categories` - Retrieve category tree.
- `GET /api/addresses` - Retrieve address hierarchies.
- `POST /api/checkout/validate` - Validate checkout cart constraints (stock, discounts).
- `POST /api/checkout/order` - Confirm and create client orders.
- `POST /api/discounts/validate` - Validate coupon code validity and min-spend.
- `POST /api/webhook/sepay` - Process SePay payment gateway notification webhooks.
- `GET /api/webhook/status/:orderId` - Long-polling check for payment status.

### Authenticated & Protected Endpoints
- `GET /api/users/:id` - Fetch user profile (Self/Admin only).
- `POST /api/users` - Create or update user profile.

### Admin-Only Endpoints
- `POST /api/products` - Create a new product.
- `PUT /api/products/:id` - Update existing product.
- `DELETE /api/products/:id` - Delete a product.
- `POST /api/categories` - Create a new product category.
- `GET /api/discounts` - Retrieve all discount codes.
- `POST /api/discounts` - Create a coupon code.
- `PUT /api/discounts/:id` - Update a coupon code.
- `DELETE /api/discounts/:id` - Delete a coupon code.
