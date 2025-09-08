package db

import (
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

var (
	db      *sql.DB
	err     error
	dbReady bool
)

func InitDB() error {
	db, err = sql.Open("sqlite3", "CalendarSync.sqlite")
	if err != nil {
		return err
	}

	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS users (
	       id INTEGER PRIMARY KEY AUTOINCREMENT,
	       password_hash TEXT NOT NULL
       )`)
	if err != nil {
		return err
	}

	dbReady = true

	return nil
}

// GetStoredPasswordHash returns the password hash from the first user row (for password-only auth)
func GetStoredPasswordHash() (string, error) {
	if !dbReady {
		return "", errors.New("DataBase not initialized")
	}
	var hash string
	err := db.QueryRow("SELECT password_hash FROM users LIMIT 1").Scan(&hash)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func StorePasswordHash(passwordHash string) error {
	if !dbReady {
		return errors.New("DataBase not initialized")
	}

	// Delete all existing rows to ensure only one password exists
	_, err := db.Exec("DELETE FROM users")
	if err != nil {
		return err
	}

	_, err = db.Exec("INSERT INTO users (password_hash) VALUES (?)", passwordHash)
	return err
}
