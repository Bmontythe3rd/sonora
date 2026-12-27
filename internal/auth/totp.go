package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpPeriod = 30
	totpDigits = 6
)

// GenerateTOTPSecret creates a cryptographically random 160-bit Base32 secret (no padding).
func GenerateTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// BuildOTPAuthURI builds the standard otpauth:// URI for authenticator apps.
func BuildOTPAuthURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return fmt.Sprintf("otpauth://totp/%s?%s", label, q.Encode())
}

// GenerateTOTPCode computes the 6-digit RFC 6238 TOTP code for a given time.
func GenerateTOTPCode(secret string, at time.Time) (string, error) {
	return generateTOTPForStep(secret, at.Unix()/totpPeriod)
}

func generateTOTPForStep(secret string, step int64) (string, error) {
	clean := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(clean)
	if err != nil {
		return "", fmt.Errorf("invalid totp secret: %w", err)
	}
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))

	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset])&0x7f)<<24 |
		(uint32(sum[offset+1])&0xff)<<16 |
		(uint32(sum[offset+2])&0xff)<<8 |
		(uint32(sum[offset+3]) & 0xff)

	otp := binCode % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

// ValidateTOTPCode validates a 6-digit TOTP code allowing +-1 time step (30s) clock skew.
func ValidateTOTPCode(secret, code string, now time.Time) bool {
	_, ok := ValidateTOTPCodeWithStep(secret, code, now, 0)
	return ok
}

// ValidateTOTPCodeWithStep validates a TOTP code and enforces RFC 6238 §5.2 replay protection
// by rejecting any time step <= lastAcceptedStep. Returns the matched step on success.
func ValidateTOTPCodeWithStep(secret, code string, now time.Time, lastAcceptedStep int64) (int64, bool) {
	cleaned := strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	cleaned = strings.ReplaceAll(cleaned, "-", "")
	if len(cleaned) != totpDigits {
		return 0, false
	}
	baseStep := now.Unix() / totpPeriod
	for _, delta := range []int64{-1, 0, 1} {
		step := baseStep + delta
		if lastAcceptedStep > 0 && step <= lastAcceptedStep {
			continue
		}
		expected, err := generateTOTPForStep(secret, step)
		if err != nil {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(expected), []byte(cleaned)) == 1 {
			return step, true
		}
	}
	return 0, false
}

// GenerateRecoveryCodes generates n high-entropy 64-bit one-time backup codes (e.g. A1B2-C3D4-E5F6-7890).
func GenerateRecoveryCodes(n int) ([]string, error) {
	codes := make([]string, 0, n)
	for i := 0; i < n; i++ {
		b := make([]byte, 8)
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
		h := strings.ToUpper(hex.EncodeToString(b))
		codes = append(codes, h[0:4]+"-"+h[4:8]+"-"+h[8:12]+"-"+h[12:16])
	}
	return codes, nil
}

// HashRecoveryCode computes a keyed HMAC-SHA256 digest of a high-entropy recovery code (fast & DoS-resistant).
func HashRecoveryCode(key, code string) string {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("sonora-recovery-v1:" + normalized))
	return "hmac:" + hex.EncodeToString(mac.Sum(nil))
}

// CheckRecoveryCode compares a user-entered recovery code against a stored digest (HMAC-SHA256 or legacy bcrypt).
func CheckRecoveryCode(key, storedHash, code string) bool {
	normalized := strings.ToUpper(strings.TrimSpace(code))
	if strings.HasPrefix(storedHash, "hmac:") {
		expected := HashRecoveryCode(key, normalized)
		return hmac.Equal([]byte(storedHash), []byte(expected))
	}
	return CheckPassword(storedHash, normalized)
}
