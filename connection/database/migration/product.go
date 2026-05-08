package migration

import (
	"database/sql"
	"log"
)

func Product(db *sql.DB) {
	queries := `CREATE TABLE IF NOT EXISTS products (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			category_id UUID NOT NULL,
            name VARCHAR(100) NOT NULL,
			price NUMERIC(15, 2) DEFAULT 0.00,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

			CONSTRAINT fk_category FOREIGN KEY(category_id) REFERENCES categories(id) ON DELETE CASCADE
        );`

	_, err := db.Exec(queries)
	if err != nil {
		log.Fatalf("Failed migration product table : %v", err)
		return
	}

	log.Println("Table products success.")
}
