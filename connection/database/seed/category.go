package seed

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
)

var category []string

func Category(db *sql.DB) {
	category = []string{
		"sayuran",
		"protein",
		"buah",
		"snack",
	}

	var exists bool
	db.QueryRow("SELECT EXISTS(SELECT 1 FROM categories)").Scan(&exists)
	if exists {
		log.Println("Category as available, skip seeding.")
		return
	}

	placeholders := make([]string, 0, len(category))
	values := make([]interface{}, 0, len(category))

	for i, name := range category {
		placeholders = append(placeholders, fmt.Sprintf("($%d)", i+1))
		values = append(values, name)
	}

	query := fmt.Sprintf("INSERT INTO categories (name) VALUES %s",
		strings.Join(placeholders, ","))

	_, err := db.Exec(query, values...)
	if err != nil {
		log.Fatalf("Failed insert data : %v", err)
		return
	}

	log.Println("Seeder category success.")
}
