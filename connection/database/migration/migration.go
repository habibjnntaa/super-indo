package migration

import (
	"database/sql"
	"log"
)

func RunMigration(db *sql.DB) {
	Category(db)
	Product(db)

	log.Println("Migration table success.")
}
