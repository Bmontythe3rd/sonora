package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token expired")
)

const (
	PurposeAccess = "access"
	Purpose2FA    = "2fa_challenge"
)

type Claims struct {
	UserID       string `json:"sub"`
	Username     string `json:"usr"`
	Role         string `json:"rol"`
	IsAdmin      bool   `json:"adm"`
	TokenVersion int    `json:"ver"`
	Purpose      string `json:"pur"`
	Exp          int64  `json:"exp"`
	Iat          int64  `json:"iat"`
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// SignToken creates a standard HS256 JWT for API access.
func SignToken(secret, userID, username, role string, isAdmin bool, tokenVersion int, ttl time.Duration) (string, error) {
	return signWithPurpose(secret, userID, username, role, isAdmin, tokenVersion, PurposeAccess, ttl)
}

// Sign2FAChallenge creates a short-lived JWT used exclusively to complete TOTP verification.
func Sign2FAChallenge(secret, userID, username, role string, isAdmin bool, tokenVersion int) (string, error) {
	return signWithPurpose(secret, userID, username, role, isAdmin, tokenVersion, Purpose2FA, 5*time.Minute)
}

func signWithPurpose(secret, userID, username, role string, isAdmin bool, tokenVersion int, purpose string, ttl time.Duration) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	now := time.Now()
	claims := Claims{
		UserID:       userID,
		Username:     username,
		Role:         role,
		IsAdmin:      isAdmin,
		TokenVersion: tokenVersion,
		Purpose:      purpose,
		Iat:          now.Unix(),
		Exp:          now.Add(ttl).Unix(),
	}
	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signingInput := header + "." + payload
	sig := computeHMAC(secret, signingInput)
	return signingInput + "." + sig, nil
}

// ParseToken validates an HS256 JWT and returns its claims.
func ParseToken(secret, token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}
	signingInput := parts[0] + "." + parts[1]
	expectedSig := computeHMAC(secret, signingInput)
	if !hmac.Equal([]byte(expectedSig), []byte(parts[2])) {
		return nil, ErrInvalidToken
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	var claims Claims
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	if time.Now().Unix() > claims.Exp {
		return nil, ErrExpiredToken
	}
	if claims.Purpose == "" {
		claims.Purpose = PurposeAccess
	}
	return &claims, nil
}

func computeHMAC(secret, input string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
