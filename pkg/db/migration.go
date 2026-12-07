package db

import (
	"errors"

	"github.com/golang-migrate/migrate/v4"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const migrationSource = "file://./migrations"

type MigrateFn func(dbUrl string) error

func ApplyPendingMigrations(dbUrl string) error {
	migrator, err := migrate.New(migrationSource, dbUrl)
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

func RollbackLastMigration(dbUrl string) error {
	migrator, err := migrate.New(migrationSource, dbUrl)
	if err != nil {
		return err
	}
	defer migrator.Close()

	return migrator.Steps(-1)
}
