package main

import (
	"fmt"
	"os"

	dbPkg "github.com/SonDo580/bookmark-manager/pkg/db"
)

func main() {
	subCmd := os.Args[1]

	var fn dbPkg.MigrateFn
	switch subCmd {
	case "up":
		fn = dbPkg.ApplyPendingMigrations
	case "down":
		fn = dbPkg.RollbackLastMigration
	default:
		panic(fmt.Sprintf("unknown subcommand %q", subCmd))
	}

	dbUrl, err := dbPkg.GetURL("")
	if err != nil {
		panic(err)
	}

	err = fn(dbUrl)
	if err != nil {
		panic(err)
	}
}
