# Migrations

inject migrations from somewhere like this

    migrations.MigrationInterfaces = append(migrations.MigrationInterfaces, &gormigrate.Migration{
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

then run migrations

    migrations.Migrate(dbInstance)


it will use ID fields for sorting then it will migrate to your database