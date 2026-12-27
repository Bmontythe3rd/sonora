package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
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
	PurposeStream = "stream"

	MinPasswordLength = 8
	MaxPasswordBytes  = 72
	bcryptCost        = 12
)

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type Claims struct {
	JTI          string `json:"jti,omitempty"`
	UserID       string `json:"sub"`
	Username     string `json:"usr"`
	Role         string `json:"rol"`
	IsAdmin      bool   `json:"adm"`
	TokenVersion int    `json:"ver"`
	Purpose      string `json:"pur"`
	Exp          int64  `json:"exp"`
	Iat          int64  `json:"iat"`
}

// ValidatePasswordPolicy enforces NIST SP 800-63B minimum length and bcrypt byte bounds.
func ValidatePasswordPolicy(password string) error {
	if len(password) < MinPasswordLength {
		return fmt.Errorf("password must be at least %d characters", MinPasswordLength)
	}
	if len([]byte(password)) > MaxPasswordBytes {
		return fmt.Errorf("password must be at most %d bytes", MaxPasswordBytes)
	}
	return nil
}

func HashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	return string(b), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// SignToken creates an HS256 JWT for API access.
func SignToken(secret, userID, username, role string, isAdmin bool, tokenVersion int, ttl time.Duration) (string, error) {
	return signWithPurpose(secret, userID, username, role, isAdmin, tokenVersion, PurposeAccess, ttl)
}

// Sign2FAChallenge creates a short-lived, unique-JTI JWT used exclusively to complete TOTP verification.
func Sign2FAChallenge(secret, userID, username, role string, isAdmin bool, tokenVersion int) (string, error) {
	return signWithPurpose(secret, userID, username, role, isAdmin, tokenVersion, Purpose2FA, 5*time.Minute)
}

// SignStreamToken creates a short-lived (15 min) media-only JWT restricted strictly to GET /api/stream/{id}.
func SignStreamToken(secret, userID, username, role string, isAdmin bool, tokenVersion int) (string, error) {
	return signWithPurpose(secret, userID, username, role, isAdmin, tokenVersion, PurposeStream, 15*time.Minute)
}

func signWithPurpose(secret, userID, username, role string, isAdmin bool, tokenVersion int, purpose string, ttl time.Duration) (string, error) {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	jtiBytes := make([]byte, 12)
	_, _ = rand.Read(jtiBytes)
	now := time.Now()
	claims := Claims{
		JTI:          hex.EncodeToString(jtiBytes),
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

// ParseToken strictly validates header alg=HS256, HMAC signature, expiration, and claims.
func ParseToken(secret, token string) (*Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, ErrInvalidToken
	}
	var hdr jwtHeader
	if err := json.Unmarshal(headerBytes, &hdr); err != nil || hdr.Alg != "HS256" || (hdr.Typ != "" && hdr.Typ != "JWT") {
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
		return nil, ErrInvalidToken
	}
	return &claims, nil
}

func computeHMAC(secret, input string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(input))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
