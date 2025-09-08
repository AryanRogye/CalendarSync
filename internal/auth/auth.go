package auth

import (
	"github.com/AryanRogye/CalendarSync/internal/db"
	"github.com/AryanRogye/CalendarSync/internal/encrypt"
	"golang.org/x/crypto/bcrypt"
)

// MARK: - Login/Authentication Functions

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
	hashedPW, err := hashPassword(password)
	if err != nil {
		return err
	}
	return db.StorePasswordHash(hashedPW)
}

// MARK: - Apple Calendar App Specific Password Functions

/// Function takes in a ecriptionKey which we
func DoesUserHaveAppleCalendarCredentials(encryptionKey []byte) (bool, string, error) {
	/// Query to see if a password exists
	exists, password, err := db.DoesUserHaveAppleCalendarCredentials()
	if err != nil {
		return false, "", err
	}

	/// Encrypt the password before returning
	encryptedPassword, err := encrypt.Encrypt(password, string(encryptionKey))

	if err != nil {
		return false, "", err
	}
	return exists, encryptedPassword, nil
}

func StoreAppleCalendarCredentials(encryptionKey []byte, icloud_email, password string) (string, error) {
	/// Hash the password before storing, this way when we get it back, we can ecrypt it for the entire app session
	/// When we need it again, we can decrypt it with the Encryption key and then unHash it for use
	hashedPW, err := hashPassword(password)
	if err != nil {
		return "", err
	}

	/// Store inside the DB the hashed password
	err = db.StoreAppleCalendarAppPasswordHash(icloud_email, hashedPW)
	if err != nil {
		return "", err
	}

	/// Encrypt the password before returning
	encryptedPassword, err := encrypt.Encrypt(password, string(encryptionKey))
	if err != nil {
		return "", err
	}
	return encryptedPassword, nil
}

func RemoveAppleCalendarCredentials() error {
	return db.RemoveAppleCalendarCredentials()
}

// MARK: - Helper Functions

// HashPassword hashes a password using bcrypt.
func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
