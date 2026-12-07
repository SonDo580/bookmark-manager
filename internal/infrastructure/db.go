package infrastructure

import (
	dbPkg "github.com/SonDo580/bookmark-manager/pkg/db"
	"gorm.io/gorm"
)

func CreateDBWithMigration() (*gorm.DB, error) {
	envPrefix := ""
	dsn, err := dbPkg.GetURL(envPrefix)
	if err != nil {
		return nil, err
	}

	err = dbPkg.ApplyPendingMigrations(dsn)
	if err != nil {
		return nil, err
	}

	return dbPkg.NewClient(envPrefix)
}
