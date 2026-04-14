# Oggree Migrations

The `migrations` package provides a unified way to manage and run database migrations for the Oggree project using `gormigrate/v2`. It supports multiple database connections by associating migrations with specific database configurations managed via `viper`.

## Important Prerequisites

Before adding a migration for a specific database name (e.g., `mysql`), you **must** ensure that the database configuration exists in your application's `viper` setup under the key `database.<name>`. 

If the `database.<name>` configuration is not found, the `AddMigration` function will **panic**.

## Usage

### 1. Adding a Migration

Inject migrations from anywhere in your application during initialization. The first parameter is the database connection name, and the second is the `gormigrate.Migration` struct.

```go
import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/oggree/migrations"
	"gorm.io/gorm"
)

// Example: Adding a migration for the "mysql" database connection
migrations.AddMigration("mysql", &gormigrate.Migration{
	ID: "20250817200300_create_auth",
	Migrate: func(tx *gorm.DB) error {
		type Auth struct {
			ID        uint64 `gorm:"primaryKey"`
			UserID    string `gorm:"not null"`
			Username  string `gorm:"type:varchar(50);unique;not null"`
			Password  string `gorm:"type:varchar(255);not null"`
			Verified  bool   `gorm:"default:false"`
			Banned    bool   `gorm:"default:false"`
			Status    bool   `gorm:"default:true"`
			CreatedAt time.Time
			UpdatedAt time.Time
		}
		return tx.AutoMigrate(&Auth{})
	},
	Rollback: func(tx *gorm.DB) error {
		return tx.Migrator().DropTable("Auth")
	},
})
```

### 2. Running Migrations

After all migrations are registered, execute them. This is typically done before starting your main application server.

```go
migrations.Migrate()
```

### How it works

When you call `migrations.Migrate()`:
1. It iterates through all registered database segments.
2. It sorts the migrations for each database sequentially using the `ID` field.
3. It applies the sorted migrations to the respective targets via the `oggree/database` instance.