package auth

import (
	"github.com/AryanRogye/CalendarSync/internal/db"
	"golang.org/x/crypto/bcrypt"
)

// HashPassword hashes a password using bcrypt.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// CheckPassword checks if the provided password matches the stored hash in the DB.
func CheckPassword(password string) (bool, error) {
	// Get the stored hash from the DB (assume only one user row)
	storedHash, err := db.GetStoredPasswordHash()
	if err != nil {
		return false, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	if err != nil {
		return false, nil // password does not match
	}
	return true, nil // password matches
}

// CreatePassword hashes the password and stores it in the DB.
func CreatePassword(password string) error {
	hashedPW, err := HashPassword(password)
	if err != nil {
		return err
	}
	return db.StorePasswordHash(hashedPW)
}
