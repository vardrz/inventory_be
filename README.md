# Inventory Backend API

Backend API untuk sistem inventory barang menggunakan Golang + Gin + Gorm + JWT + MariaDB.

## Tech Stack

- **Golang** - Programming language
- **Gin** - Web framework
- **Gorm** - ORM for database operations
- **JWT** - Authentication
- **Bcrypt** - Password hashing
- **MariaDB** - Database

## Features

- ✅ Authentication dengan JWT (Register & Login)
- ✅ Master Data Gudang (Warehouse)
- ✅ Master Data Supplier
- ✅ Master Data Jenis (Product Type)
- ✅ Master Data Satuan (Unit)
- ✅ Master Data Product dengan relasi
- ✅ Transaction Management (Stock In/Out) dengan automatic stock update
- ✅ Standardized JSON Response Format
- ✅ JWT Middleware untuk protected routes

## Quick Start

### Prerequisites

- Go 1.20+
- MariaDB 10.x
- Database `inventory_be` sudah dibuat

### Installation

1. Install dependencies:
```bash
go mod download
```

2. Konfigurasi environment variables di `.env`:
```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=inventory_be
JWT_SECRET=inventory-backend-jwt-secret-key-2024
SERVER_PORT=8080
```

3. Run server:
```bash
go run main.go
```

Server akan berjalan di http://localhost:8080

Database tables akan otomatis di-migrate saat pertama kali run.

## API Documentation

### Response Format

Semua API response menggunakan format standar:

**Success (tanpa pagination):**
```json
{
  "success": true,
  "error": null,
  "data": { ... }
}
```

**Success (dengan pagination - search endpoints):**
```json
{
  "success": true,
  "error": null,
  "data": [ ... ],
  "count": 100
}
```
- `count`: Total semua data yang match filter
- `data`: Data yang di-return sesuai limit pagination

**Error:**
```json
{
  "success": false,
  "error": "error message",
  "data": null
}
```

### Authentication (Public)

#### Register
```bash
POST /api/auth/register
Content-Type: application/json

{
  "username": "admin",
  "email": "admin@example.com",
  "password": "password123"
}
```

#### Login
```bash
POST /api/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "password123"
}
```

### Protected Endpoints

Semua endpoint dibawah ini memerlukan JWT token di header:
```
Authorization: Bearer <your-token>
```

#### Gudang (Warehouse)
- `POST /api/gudang` - Create gudang
- `GET /api/gudang` - Get all gudang
- `GET /api/gudang/:id` - Get gudang by ID
- `PUT /api/gudang/:id` - Update gudang
- `DELETE /api/gudang/:id` - Delete gudang
- `POST /api/gudang/search` - Search dengan pagination
  - Query params: `page`, `limit`, `order`

#### Supplier
- `POST /api/supplier` - Create supplier
- `GET /api/supplier` - Get all supplier
- `GET /api/supplier/:id` - Get supplier by ID
- `PUT /api/supplier/:id` - Update supplier
- `DELETE /api/supplier/:id` - Delete supplier
- `POST /api/supplier/search` - Search dengan pagination
  - Query params: `page`, `limit`, `order`

#### Jenis (Product Type)
- `POST /api/jenis` - Create jenis
- `GET /api/jenis` - Get all jenis
- `GET /api/jenis/:id` - Get jenis by ID
- `PUT /api/jenis/:id` - Update jenis
- `DELETE /api/jenis/:id` - Delete jenis
- `POST /api/jenis/search` - Search dengan pagination
  - Query params: `page`, `limit`, `order`

#### Satuan (Unit)
- `POST /api/satuan` - Create satuan
- `GET /api/satuan` - Get all satuan
- `GET /api/satuan/:id` - Get satuan by ID
- `PUT /api/satuan/:id` - Update satuan
- `DELETE /api/satuan/:id` - Delete satuan
- `POST /api/satuan/search` - Search dengan pagination
  - Query params: `page`, `limit`, `order`

#### Product
- `POST /api/product` - Create product
- `GET /api/product` - Get all products (with relations)
- `GET /api/product/:id` - Get product by ID (with relations)
- `PUT /api/product/:id` - Update product
- `DELETE /api/product/:id` - Delete product
- `POST /api/product/search` - Search dengan pagination & filtering
  - Query params: `page`, `limit`, `order`
  - Filter params: `supplier_m_id`, `jenis_m_id`, `gudang_m_id`, `qr_code`

#### Transaction
- `POST /api/transaction` - Create transaction (auto update stock)
- `GET /api/transaction` - Get all transactions
- `GET /api/transaction/:id` - Get transaction by ID
- `GET /api/transaction/product/:productId` - Get transactions by product
- `POST /api/transaction/search` - Search dengan pagination & filtering
  - Query params: `page`, `limit`, `order`
  - Filter params: `type` (in/out), `datetime_from`, `datetime_to`

## Database Schema

### Tables

1. **users** - Authentication
   - username, email, password (hashed)

2. **gudang_m** - Warehouse master
   - code, name, desc (nullable)

3. **supplier_m** - Supplier master
   - code, name, address, phone (nullable), email (nullable)

4. **jenis_m** - Product type master
   - name, desc (nullable)

5. **satuan_m** - Unit master
   - name

6. **product_m** - Product master
   - jenis_m_id, gudang_m_id, satuan_m_id, supplier_m_id (nullable)
   - code, name, price, stock, qr_code (string), image (nullable)

7. **masuk_keluar_t** - Transaction table
   - transaction_id, type (in/out), datetime
   - product_m_id, qty

Semua tabel menggunakan `gorm.Model` dengan soft delete.

## Project Structure

```
inventory_be/
├── config/          # Database configuration
├── controllers/     # HTTP handlers
├── dto/             # Data Transfer Objects
├── middlewares/     # JWT middleware
├── models/          # Database models
├── repository/      # Database operations
├── routes/          # Route configuration
├── services/        # Business logic
├── utils/           # JWT & response helpers
└── main.go          # Entry point
```

## Example Usage

### 1. Register User
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","email":"admin@test.com","password":"admin123"}'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'
```

### 3. Create Product (dengan JWT)
```bash
curl -X POST http://localhost:8080/api/product \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "jenis_m_id": 1,
    "gudang_m_id": 1,
    "satuan_m_id": 1,
    "code": "PRD001",
    "name": "Laptop",
    "price": 15000000,
    "qr_code": "QR001"
  }'
```

### 4. Create Transaction (Stock In)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "type": "in",
    "datetime": "2024-12-06T12:00:00Z",
    "product_m_id": 1,
    "qty": 10
  }'
```

### 5. Search dengan Pagination
```bash
curl -X POST http://localhost:8080/api/gudang/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "page": 1,
    "limit": 10,
    "order": "name ASC"
  }'
```

Response:
```json
{
  "success": true,
  "error": null,
  "data": [
    {
      "id": 1,
      "code": "GD001",
      "name": "Gudang A",
      "desc": "Gudang utama"
    }
  ],
  "count": 25
}
```

### 6. Search Product dengan Filter
```bash
curl -X POST http://localhost:8080/api/product/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "page": 1,
    "limit": 20,
    "order": "price DESC",
    "jenis_m_id": 1,
    "gudang_m_id": 2,
    "supplier_m_id": 3
  }'
```

### 7. Search Transaction dengan Filter Datetime
```bash
curl -X POST http://localhost:8080/api/transaction/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "page": 1,
    "limit": 10,
    "order": "datetime DESC",
    "type": "in",
    "datetime_from": "2024-12-01T00:00:00Z",
    "datetime_to": "2024-12-31T23:59:59Z"
  }'
```

## Features

- ✅ JWT Authentication (24-hour token)
- ✅ Password Hashing dengan Bcrypt
- ✅ RESTful API Design
- ✅ CRUD untuk semua master data
- ✅ Transaction Management dengan auto stock update
- ✅ Search & Pagination untuk semua entities
- ✅ Advanced Filtering (Product & Transaction)
- ✅ Soft Delete (Gorm)
- ✅ Database Auto Migration
- ✅ Standardized JSON Response
- ✅ Request Validation
- ✅ Foreign Key Relations dengan Preload
