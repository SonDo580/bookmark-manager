package db

import (
	"errors"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"gorm.io/gorm"

	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const migrationSource = "file://./migrations"

func createMigrator(db *gorm.DB) (*migrate.Migrate, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{})
	if err != nil {
		return nil, err
	}

	return migrate.NewWithDatabaseInstance(migrationSource, db.Name(), driver)
}

type MigrateFn func(*gorm.DB) error

func ApplyPendingMigrations(db *gorm.DB) error {
	migrator, err := createMigrator(db)
	if err != nil {
		return err
	}

	err = migrator.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}

func RollbackLastMigration(db *gorm.DB) error {
	migrator, err := createMigrator(db)
	if err != nil {
		return err
	}

	return migrator.Steps(-1)
}
