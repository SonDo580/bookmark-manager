package db

import (
	"errors"

	"github.com/golang-migrate/migrate/v4"
	"gorm.io/gorm"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const migrationSource = "file://./migrations"

type MigrateFn func(*gorm.DB) error

func ApplyPendingMigrations(dsn string) error {
	migrator, err := migrate.New(migrationSource, dsn)
	if err != nil {
		return err
	}
	defer migrator.Close()

	err = migrator.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}

func RollbackLastMigration(dsn string) error {
	migrator, err := migrate.New(migrationSource, dsn)
	if err != nil {
		return err
	}
	defer migrator.Close()

	return migrator.Steps(-1)
}
