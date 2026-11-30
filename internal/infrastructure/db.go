package infrastructure

import (
	dbPkg "github.com/SonDo580/bookmark-manager/pkg/db"
	"gorm.io/gorm"
)

func CreateDBWithMigration() (*gorm.DB, error) {
	db, err := dbPkg.NewClient("")
	if err != nil {
		return nil, err
	}

	err = dbPkg.ApplyPendingMigrations(db)
	if err != nil {
		return nil, err
	}

	return db, nil
}
