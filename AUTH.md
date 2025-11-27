# Authentication Documentation

## Overview
This API uses JWT (JSON Web Tokens) for authentication with bcrypt password hashing.

## Environment Variables
- `JWT_SECRET`: Secret key for signing JWT tokens (defaults to a dev key if not set)

## Endpoints

### Public Endpoints (No Authentication Required)
- `POST /register` - Create a new user account
- `POST /login` - Login and receive a JWT token
- `GET /products` - List all products
- `GET /products/{id}` - Get a specific product
- `GET /orders` - List all orders
- `GET /orders/{id}` - Get a specific order

### Protected Endpoints (Authentication Required)
- `POST /order` - Place a new order (requires valid JWT)
- `DELETE /orders/{id}` - Delete an order (requires valid JWT)

### Admin-Only Endpoints (Admin Authentication Required)
- `POST /products` - Create a new product
- `PUT /products/{id}` - Update a product
- `DELETE /products/{id}` - Delete a product

## Usage Examples

### 1. Register a New User
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john",
    "email": "john@example.com",
    "password": "securepass123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "securepass123"
  }'
```

Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

### 3. Access Protected Endpoint
Use the token from login in the `Authorization` header:

```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -d '{
    "name": "New Product",
    "price_in_cents": 2999
  }'
```

## Making a User an Admin

By default, users are created with `is_admin = false`. To make a user an admin, you'll need to update the database directly:

```sql
UPDATE users SET is_admin = true WHERE email = 'admin@example.com';
```

## Token Details
- **Expiration**: 24 hours
- **Claims**:
  - `user_id`: User's ID
  - `is_admin`: Boolean indicating admin status
  - `exp`: Expiration timestamp
  - `iat`: Issued at timestamp

## Security Notes
1. Always use HTTPS in production
2. Set a strong `JWT_SECRET` environment variable
3. Store tokens securely on the client side (avoid localStorage for sensitive apps)
4. Passwords are hashed using bcrypt before storage
5. Never log or expose JWT tokens in production logs
