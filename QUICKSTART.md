# Quick Start Guide

## 1. Setup

### Windows:
```bash
# Run setup script
setup.bat

# Or manually:
go mod download
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go -o docs
```

### Linux/Mac:
```bash
chmod +x setup.sh
./setup.sh
```

## 2. Database Setup

```bash
# Create PostgreSQL database
createdb warehouse_db

# Or in psql:
CREATE DATABASE warehouse_db;
```

Update `.env` file with your credentials:
```
DATABASE_URL=host=localhost user=postgres password=yourpassword dbname=warehouse_db port=5432 sslmode=disable TimeZone=UTC
PORT=8080
```

## 3. Run the Server

```bash
go run cmd/api/main.go
```

The application will:
- Connect to PostgreSQL
- Run automatic migrations
- Start server on port 8080
- Serve Swagger docs at `/swagger/index.html`

## 4. Test the API

### Create a Product
```bash
curl -X POST http://localhost:8080/api/v1/products \
  -H "Content-Type: application/json" \
  -d '{
    "sku": "PROD001",
    "name": "Laptop",
    "description": "Dell XPS 15",
    "unit_price": 1299.99
  }'
```

### Create a Warehouse
```bash
curl -X POST http://localhost:8080/api/v1/warehouses \
  -H "Content-Type: application/json" \
  -d '{
    "code": "WH001",
    "name": "Main Warehouse",
    "location": "New York",
    "max_capacity": 10000
  }'
```

### Add Stock
```bash
curl -X POST http://localhost:8080/api/v1/inventory/add \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "warehouse_id": 1,
    "quantity": 100,
    "notes": "Initial stock"
  }'
```

### Transfer Stock (The Deep Detail Feature!)
```bash
curl -X POST http://localhost:8080/api/v1/inventory/transfer \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "source_warehouse_id": 1,
    "dest_warehouse_id": 2,
    "quantity": 50,
    "notes": "Monthly restock"
  }'
```

This will:
1. Start a PostgreSQL transaction
2. Lock the source row with `FOR UPDATE`
3. Validate source has sufficient quantity
4. Check destination warehouse capacity
5. Update both warehouses atomically
6. Log the movement
7. Commit or rollback on error

### View Stock Movements
```bash
curl http://localhost:8080/api/v1/movements
```

## 5. Swagger UI

Open your browser and navigate to:
```
http://localhost:8080/swagger/index.html
```

Here you can:
- See all available endpoints
- Try API calls interactively
- View request/response schemas
- Download OpenAPI specification

## 6. Health Check

```bash
curl http://localhost:8080/health
```

## Key Features Demonstrated

### Composite Primary Key
`StockItem` uses `(product_id, warehouse_id)` as composite key:
```go
type StockItem struct {
    ProductID   uint `gorm:"primaryKey"`
    WarehouseID uint `gorm:"primaryKey"`
    Quantity    int
}
```

### Transaction with Row Locking
```go
tx := db.Begin()
sourceStock, _ := repo.FindByCompositeKeyWithLock(tx, productID, warehouseID)
// Uses: .Set("gorm:query_option", "FOR UPDATE")
```

### Capacity Validation
```go
currentTotal, _ := repo.GetTotalQuantityInWarehouse(warehouseID)
if currentTotal + quantity > warehouse.MaxCapacity {
    return error
}
```

### Rollback on Error
```go
defer func() {
    if r := recover(); r != nil {
        tx.Rollback()
    }
}()
```

## Architecture Benefits

1. **Repository Pattern**: Database logic isolated in repositories
2. **Service Layer**: Business logic separate from controllers
3. **Dependency Injection**: Clean separation of concerns
4. **Interface-Driven**: Easy to mock for testing
5. **Swagger Integration**: Auto-generated, always up-to-date docs
6. **Transaction Safety**: ACID compliance with PostgreSQL

## Troubleshooting

### Can't connect to database
- Ensure PostgreSQL is running
- Check credentials in `.env`
- Verify database exists

### Swagger not generating
- Ensure swag is installed: `go install github.com/swaggo/swag/cmd/swag@latest`
- Regenerate: `swag init -g cmd/api/main.go -o docs`

### Port already in use
- Change PORT in `.env` file
- Or kill the process using port 8080

## Next Steps

1. Add authentication/authorization
2. Implement pagination metadata
3. Add more complex queries
4. Create comprehensive tests
5. Add Redis caching
6. Implement webhooks for stock alerts
7. Add batch operations
8. Create scheduled jobs for reports
