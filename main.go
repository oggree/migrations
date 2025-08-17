package migrations

import (
	"log"
	"sort"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var MigrationInterfaces = []*gormigrate.Migration{}

type Migrations struct{}

func Migrate(db *gorm.DB) {
	var migrationListSorted = []*gormigrate.Migration{}
	var migrationMap = map[string]*gormigrate.Migration{}
	var migrationIDs = []string{}

	for i := 0; i < len(MigrationInterfaces); i++ {
		migrationIDs = append(migrationIDs, MigrationInterfaces[i].ID)
		migrationMap[MigrationInterfaces[i].ID] = MigrationInterfaces[i]
	}

	sort.Strings(migrationIDs)

	for _, id := range migrationIDs {
		migrationListSorted = append(migrationListSorted, migrationMap[id])
	}

	m := gormigrate.New(db, gormigrate.DefaultOptions, migrationListSorted)

	if err := m.Migrate(); err != nil {
		log.Fatalf("Could not migrate: %v", err)
	}
	log.Printf("Migration did run successfully")
}
