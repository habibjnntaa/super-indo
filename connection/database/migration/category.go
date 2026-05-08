package migration

import (
	"database/sql"
	"log"
)

func Category(db *sql.DB) {
	queries := `CREATE TABLE IF NOT EXISTS categories (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            name VARCHAR(100) NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
        );`

	_, err := db.Exec(queries)
	if err != nil {
		log.Fatalf("Failed migration category table : %v", err)
		return
	}

	log.Println("Table categories success.")
}
