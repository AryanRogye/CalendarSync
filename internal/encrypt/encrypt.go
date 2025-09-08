package encrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
)

// Encrypts plainText with key (must be 16, 24, or 32 bytes for AES-128/192/256)
func Encrypt(plainText, key string) (string, error) {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	cipherText := aesGCM.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

// Decrypts cipherText with key
func Decrypt(cipherText, key string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := aesGCM.NonceSize()
	nonce, cipherData := data[:nonceSize], data[nonceSize:]
	plainText, err := aesGCM.Open(nil, nonce, cipherData, nil)
	if err != nil {
		return "", err
	}
	return string(plainText), nil
}

func CheckEncryptionKey() ([]byte, error) {

	// 1. Check environment variable
	key := os.Getenv("APP_ENCRYPTION_KEY")
	if key != "" {
		decoded, err := base64.StdEncoding.DecodeString(key)
		if err == nil && (len(decoded) == 32) {
			return decoded, nil
		}
	}

	// 2. Check for local file
	if data, err := os.ReadFile("encryption.key"); err == nil {
		if len(data) == 44 { // base64-encoded 32 bytes
			decoded, err := base64.StdEncoding.DecodeString(string(data))
			if err == nil && len(decoded) == 32 {
				return decoded, nil
			}
		}
	}

	/// Just Return nil if no key found
	return nil, errors.New("no valid encryption key found")
}

func GenerateAndStoreEncryptionKey() ([]byte, error) {
	newKey := make([]byte, 32)
	if _, err := rand.Read(newKey); err != nil {
		return nil, err
	}
	encoded := base64.StdEncoding.EncodeToString(newKey)
	if err := os.WriteFile("encryption.key", []byte(encoded), 0600); err != nil {
		return nil, err
	}
	fmt.Println("Generated new encryption key and saved to encryption.key")
	return newKey, nil
}
