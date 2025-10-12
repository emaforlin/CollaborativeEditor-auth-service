# Database Migrations

This directory contains the database migration script using GORM's AutoMigrate functionality.

## Usage

To run migrations:

```bash
cd migrations
go run migrate.go
```

## Environment Variables

The migration script uses the following environment variables:

- `DB_USER` - Database username (default: "postgres")
- `DB_PASSWORD` - Database password (default: "password")
- `DB_HOST` - Database host (default: "localhost")
- `DB_PORT` - Database port (default: 5432)
- `DB_NAME` - Database name (default: "auth_service")

## Adding New Models

To add new models to the migration:

1. Create your model in the `models` package
2. Add the model to the `models` slice in `migrate.go`

Example:

```go
// In models/role.go
type Role struct {
    ID   uint   `gorm:"primarykey"`
    Name string `gorm:"unique"`
}

// In migrate.go
models := []interface{}{
    &models.User{},
    &models.Role{}, // Add new model here
}
```

## Features

- **Extensible**: Easy to add new models
- **Environment-based**: Configuration through environment variables
- **Simple**: Uses GORM's AutoMigrate for automatic schema management
- **Error handling**: Proper error reporting and logging
