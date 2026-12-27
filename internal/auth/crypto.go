package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

const encPrefix = "v1:"

func deriveDomainKey(masterSecret, purpose string) []byte {
	mac := hmac.New(sha256.New, []byte(masterSecret))
	mac.Write([]byte("sonora-key-derivation-v1:" + purpose))
	return mac.Sum(nil)
}

func legacyKey(masterSecret string) []byte {
	sum := sha256.Sum256([]byte("sonora-nas-cred-key:" + masterSecret))
	return sum[:]
}

// EncryptSecret encrypts a sensitive string (NAS password, TOTP secret) using AES-256-GCM.
func EncryptSecret(masterSecret, plaintext string) (string, error) {
	return EncryptSecretWithPurpose(masterSecret, "default", plaintext)
}

func EncryptSecretWithPurpose(masterSecret, purpose, plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	block, err := aes.NewCipher(deriveDomainKey(masterSecret, purpose))
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), []byte(purpose))
	return encPrefix + base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptSecret decrypts an AES-256-GCM encrypted string (with backwards compatibility for legacy v0 ciphertexts).
func DecryptSecret(masterSecret, encoded string) (string, error) {
	return DecryptSecretWithFallback(masterSecret, "", "default", encoded)
}

func DecryptSecretWithFallback(primaryKey, legacyMaster, purpose, encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	if strings.HasPrefix(encoded, encPrefix) {
		raw := strings.TrimPrefix(encoded, encPrefix)
		if plain, err := decryptGCM(deriveDomainKey(primaryKey, purpose), raw, []byte(purpose)); err == nil {
			return plain, nil
		}
		if legacyMaster != "" && legacyMaster != primaryKey {
			if plain, err := decryptGCM(deriveDomainKey(legacyMaster, purpose), raw, []byte(purpose)); err == nil {
				return plain, nil
			}
		}
		return "", fmt.Errorf("failed to decrypt secret")
	}

	// Legacy v0 format fallback
	if plain, err := decryptGCM(legacyKey(primaryKey), encoded, nil); err == nil {
		return plain, nil
	}
	if legacyMaster != "" && legacyMaster != primaryKey {
		if plain, err := decryptGCM(legacyKey(legacyMaster), encoded, nil); err == nil {
			return plain, nil
		}
	}
	return "", fmt.Errorf("failed to decrypt legacy secret")
}

func decryptGCM(key []byte, b64 string, aad []byte) (string, error) {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(data) < ns {
		return "", fmt.Errorf("ciphertext too short")
	}
	plain, err := gcm.Open(nil, data[:ns], data[ns:], aad)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
