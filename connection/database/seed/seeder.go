package seed

import (
	"database/sql"
	"log"
)

func SeedData(db *sql.DB) {
	Category(db)

	log.Println("Seeder has been success.")
}
