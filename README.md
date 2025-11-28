# E-Commerce API

Go REST API for e-commerce with JWT auth, PostgreSQL, and role-based access.

**Tech Stack**: Go 1.21+ | Chi Router | PostgreSQL | JWT | Bcrypt

---

## Quick Start

### Setup
```bash
# Set environment
export GOOSE_DBSTRING="host=127.0.0.1 user=postgres password=postgres dbname=ecom sslmode=disable"
export JWT_SECRET="your-secret-key-min-32-chars"

# Create database
createdb -U postgres ecom

# Run migrations
goose -dir ./migrations postgres "$GOOSE_DBSTRING" up

# Start server
go run cmd/*.go
```

Server: `http://localhost:8081`

---

## API Endpoints

### Public Routes
- `GET /health` - Health check
- `POST /register` - Register user
- `POST /login` - Login user (returns JWT token)
- `GET /products` - List products
- `GET /products/{id}` - Get product
- `GET /orders` - List orders
- `GET /orders/{id}` - Get order

### Protected Routes (Requires JWT Token)
- `POST /order` - Place order
- `DELETE /orders/{id}` - Delete order

### Admin Routes (Admin-Only)
- `POST /products` - Create product
- `PUT /products/{id}` - Update product
- `DELETE /products/{id}` - Delete product

---

## Project Structure
```
api_e/
├── cmd/
│   ├── main.go          # Entry point
│   └── api.go           # Routes & middleware
├── internal/
│   ├── auth/            # JWT middleware
│   ├── orders/          # Order service
│   ├── products/        # Product service
│   ├── users/           # User auth
│   └── adapters/psql/   # Database layer
└── migrations/          # DB schemas
```

---

## Example Usage

### Register
```bash
curl -X POST http://localhost:8081/register \
  -H "Content-Type: application/json" \
  -d '{"username":"john","email":"john@example.com","password":"Pass123!"}'
```

### Login
```bash
TOKEN=$(curl -s -X POST http://localhost:8081/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"Pass123!"}' | jq -r '.token')
```

### Get Products
```bash
curl http://localhost:8081/products
```

### Place Order
```bash
curl -X POST http://localhost:8081/order \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"product_id":1,"quantity":2}'
```

---

## Authentication
- JWT tokens with 24-hour expiration
- Passwords hashed with bcrypt
- Include token: `Authorization: Bearer <token>`

---

## Make User Admin
```sql
UPDATE users SET is_admin = true WHERE email = 'admin@example.com';
```

---

## Troubleshooting

**DB Connection Error**: Use TCP instead of Unix socket
```bash
export GOOSE_DBSTRING="host=127.0.0.1 user=postgres password=postgres dbname=ecom sslmode=disable"
```

**Install Goose**:
```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

