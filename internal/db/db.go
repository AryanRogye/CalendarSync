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

	// Create apple_calendar_credentials table for Apple Calendar credentials
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS apple_calendar_credentials (
	       id INTEGER PRIMARY KEY AUTOINCREMENT,
		   icloud_email TEXT NOT NULL,
	       password_hash TEXT NOT NULL,
	       created_at DATETIME DEFAULT CURRENT_TIMESTAMP
       )`)
	if err != nil {
		return err
	}

	dbReady = true

	return nil
}

// MARK: - Users Table Functions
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

// MARK: - Apple Calendar App Password Functions

// / function will verify if there is an apple calendar app password stored in the db
// / we will return the password hash if it exists, so we can encrypt/decrypt the password
func DoesUserHaveAppleCalendarCredentials() (bool, string, error) {
	if !dbReady {
		return false, "", errors.New("DataBase not initialized")
	}

	var count int
	var email sql.NullString

	err := db.QueryRow("SELECT COUNT(*), icloud_email FROM apple_calendar_credentials").Scan(&count, &email)

	if err != nil {
		return false, "", err
	}

	if !email.Valid {
		return false, "", nil
	}

	return count > 0, email.String, nil
}

func StoreAppleCalendarAppPasswordHash(icloud_email string, passwordHash string) error {
	if !dbReady {
		return errors.New("DataBase not initialized")
	}

	// Delete all existing rows to ensure only one Apple Calendar app password exists
	_, err := db.Exec("DELETE FROM apple_calendar_credentials WHERE icloud_email = ?", icloud_email)
	if err != nil {
		return err
	}

	_, err = db.Exec("INSERT INTO apple_calendar_credentials (icloud_email, password_hash) VALUES (?, ?)", icloud_email, passwordHash)
	return err
}

func RemoveAppleCalendarCredentials() error {
	if !dbReady {
		return errors.New("DataBase not initialized")
	}

	_, err := db.Exec("DELETE FROM apple_calendar_credentials")
	return err
}

// MARK: - Close DB Connection
func CloseDB() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// GetDB returns the database connection for health checks
func GetDB() *sql.DB {
	return db
}

// IsDBReady returns whether the database is initialized and ready
func IsDBReady() bool {
	return dbReady && db != nil
}
