package migrations

import (
	"fmt"
	"log"
	"sort"

	"github.com/go-gormigrate/gormigrate/v2"
	"github.com/oggree/database"
	"github.com/spf13/viper"
)

var MigrationInterfaces map[string][]*gormigrate.Migration

type Migrations struct{}

func Migrate() {
	for s, migrations := range MigrationInterfaces {
		db := database.GetInstance(s).DB

		var migrationListSorted []*gormigrate.Migration
		var migrationMap = map[string]*gormigrate.Migration{}
		var migrationIDs []string

		for i := 0; i < len(migrations); i++ {
			migrationIDs = append(migrationIDs, migrations[i].ID)
			migrationMap[migrations[i].ID] = migrations[i]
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
}

func AddMigration(database string, migration *gormigrate.Migration) {
	dbConfigExist := viper.IsSet(fmt.Sprintf("database.%s", database))
	if !dbConfigExist {
		panic(fmt.Sprintf("Migration AddMigration Error: Database config not found for %s", database))
		return
	}
	if MigrationInterfaces == nil {
		MigrationInterfaces = make(map[string][]*gormigrate.Migration)
	}

	MigrationInterfaces[database] = append(MigrationInterfaces[database], migration)
}
