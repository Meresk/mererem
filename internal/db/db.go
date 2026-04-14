package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init(dbPath string) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Fatalf("failed to create db dir: %v", err)
	}

	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}

	if err := DB.Ping(); err != nil {
		log.Fatalf("failed to ping db: %v", err)
	}

	if _, err := DB.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		log.Fatalf("failed to enable foreign keys: %v", err)
	}

	createTables()
	log.Println("✅ database initialized")
}

func createTables() {
	userTable := `
		CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		telegram_id INTEGER NOT NULL UNIQUE,
		username TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`

	/*
	* Reminders table
	 */
	remiTable := `
		CREATE TABLE IF NOT EXISTS remi (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,

		name TEXT NOT NULL,
		description TEXT,

		schedule_type TEXT NOT NULL, 
		-- daily / weekly / monthly / interval

		time_from TEXT,
		time_to TEXT,

		interval_minutes INTEGER,

		message TEXT NOT NULL,

		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,

		FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	`

	if _, err := DB.Exec(userTable); err != nil {
		log.Fatalf("failed to create users table: %v", err)
	}

	if _, err := DB.Exec(remiTable); err != nil {
		log.Fatalf("failed to create remi table: %v", err)
	}

}
