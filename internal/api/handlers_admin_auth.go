package api

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/sonora-music/sonora/internal/auth"
	"github.com/sonora-music/sonora/internal/db"
)

const (
	maxLoginAttemptsPerWindow = 10
	loginRateWindow           = 10 * time.Minute
	max2FAChallengeFailures   = 5
)

func (s *Server) decryptTOTPSecret(stored string) string {
	if stored == "" {
		return ""
	}
	if plain, err := auth.DecryptSecretWithFallback(s.encryptionKey(), s.cfg.JWTSecret, "totp", stored); err == nil {
		return plain
	}
	// Backwards compatibility for pre-hardening plaintext Base32 secrets
	return stored
}

// --- Short-lived Stream-Only Token Issuance ---

func (s *Server) handleIssueStreamToken(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if !u.CanStream {
		writeError(w, http.StatusForbidden, "streaming access is disabled for your account")
		return
	}
	st, err := auth.SignStreamToken(s.cfg.JWTSecret, u.ID, u.Username, u.Role, u.IsAdmin, u.TokenVersion)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue stream token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"streamToken": st,
		"expiresIn":   900,
	})
}

// --- 2FA Login Completion & Self-Service Account Security ---

func (s *Server) handleLogin2FA(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r, s.cfg.TrustProxy)
	if !s.limiter.Allow("2fa_ip:"+ip, 20, 10*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many verification attempts, please try again later")
		return
	}

	var req struct {
		ChallengeToken string `json:"challengeToken"`
		Code           string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	claims, err := auth.ParseToken(s.cfg.JWTSecret, strings.TrimSpace(req.ChallengeToken))
	if err != nil || claims.Purpose != auth.Purpose2FA {
		writeError(w, http.StatusUnauthorized, "2FA challenge expired or invalid, please sign in again")
		return
	}
	if !s.limiter.CheckChallengeAllowed(claims.JTI, max2FAChallengeFailures) {
		writeError(w, http.StatusTooManyRequests, "2FA challenge invalidated after too many attempts, please sign in again")
		return
	}

	user, err := s.db.GetUserByID(claims.UserID)
	if err != nil || !user.IsActive {
		writeError(w, http.StatusUnauthorized, "account unavailable")
		return
	}
	if !user.TOTPEnabled || user.TOTPSecret == "" {
		writeError(w, http.StatusBadRequest, "2FA is not enabled on this account")
		return
	}

	if !s.verifyTOTPOrRecovery(user, req.Code) {
		s.limiter.RecordChallengeFailure(claims.JTI, max2FAChallengeFailures)
		writeError(w, http.StatusUnauthorized, "invalid authenticator or recovery code")
		return
	}

	s.limiter.BurnChallenge(claims.JTI)
	s.db.RecordLogin(user.ID)
	token, err := auth.SignToken(s.cfg.JWTSecret, user.ID, user.Username, user.Role, user.IsAdmin, user.TokenVersion, tokenTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sign token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"user":  user,
	})
}

func (s *Server) verifyTOTPOrRecovery(user *db.User, code string) bool {
	plainSecret := s.decryptTOTPSecret(user.TOTPSecret)
	if step, ok := auth.ValidateTOTPCodeWithStep(plainSecret, code, time.Now(), user.TOTPLastStep); ok {
		s.db.UpdateTOTPLastStep(user.ID, step)
		return true
	}
	// Check single-use recovery backup codes
	hashes := s.db.GetTOTPRecoveryHashes(user)
	for i, h := range hashes {
		if auth.CheckRecoveryCode(s.encryptionKey(), h, code) {
			remaining := append([]string{}, hashes[:i]...)
			remaining = append(remaining, hashes[i+1:]...)
			_ = s.db.SaveTOTPRecoveryHashes(user.ID, remaining)
			return true
		}
	}
	return false
}

func (s *Server) handle2FASetup(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u.TOTPEnabled {
		writeError(w, http.StatusConflict, "2FA is already enabled on this account")
		return
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate secret")
		return
	}
	encSecret, err := auth.EncryptSecretWithPurpose(s.encryptionKey(), "totp", secret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encrypt secret")
		return
	}
	if err := s.db.SavePendingTOTPSecret(u.ID, encSecret); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to save setup state")
		return
	}
	uri := auth.BuildOTPAuthURI("Sonora", u.Username, secret)
	qrDataURL, err := auth.QRCodeDataURL(uri)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate qr code")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"secret":     secret,
		"otpauthUrl": uri,
		"qrDataUrl":  qrDataURL,
	})
}

func (s *Server) handle2FAVerify(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if !s.limiter.Allow("2fa_verify:"+u.ID, 10, 10*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many verification attempts, please try again later")
		return
	}
	var req struct {
		Code string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if u.TOTPPendingSecret == "" {
		writeError(w, http.StatusBadRequest, "no pending 2FA setup found, start setup again")
		return
	}
	plainPending := s.decryptTOTPSecret(u.TOTPPendingSecret)
	step, ok := auth.ValidateTOTPCodeWithStep(plainPending, req.Code, time.Now(), 0)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid 6-digit verification code")
		return
	}
	recoveryCodes, err := auth.GenerateRecoveryCodes(8)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate recovery codes")
		return
	}
	hashes := make([]string, 0, len(recoveryCodes))
	for _, c := range recoveryCodes {
		hashes = append(hashes, auth.HashRecoveryCode(s.encryptionKey(), c))
	}
	encSecret, err := auth.EncryptSecretWithPurpose(s.encryptionKey(), "totp", plainPending)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encrypt 2FA secret")
		return
	}
	if err := s.db.EnableTOTP(u.ID, encSecret, hashes, step); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to enable 2FA")
		return
	}
	updated, _ := s.db.GetUserByID(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled":       true,
		"recoveryCodes": recoveryCodes,
		"user":          updated,
	})
}

func (s *Server) handle2FADisable(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if !s.limiter.Allow("2fa_disable:"+u.ID, 10, 10*time.Minute) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please wait before retrying")
		return
	}
	if !u.TOTPEnabled {
		writeError(w, http.StatusBadRequest, "2FA is not enabled")
		return
	}
	var req struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !auth.CheckPassword(u.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "incorrect password")
		return
	}
	if !s.verifyTOTPOrRecovery(u, req.Code) {
		writeError(w, http.StatusUnauthorized, "invalid authenticator or recovery code")
		return
	}
	if err := s.db.DisableTOTP(u.ID, false); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to disable 2FA")
		return
	}
	updated, _ := s.db.GetUserByID(u.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"enabled": false,
		"user":    updated,
	})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !auth.CheckPassword(u.PasswordHash, req.CurrentPassword) {
		writeError(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	if err := auth.ValidatePasswordPolicy(req.NewPassword); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	newVer, err := s.db.UpdatePassword(u.ID, hash)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update password")
		return
	}
	token, err := auth.SignToken(s.cfg.JWTSecret, u.ID, u.Username, u.Role, u.IsAdmin, newVer, tokenTTL)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue new token")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":    true,
		"token": token,
	})
}

// --- Admin User Management & Access Control ---

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.db.ListUsers()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list users")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username           string `json:"username"`
		DisplayName        string `json:"displayName"`
		Password           string `json:"password"`
		Role               string `json:"role"`
		IsActive           *bool  `json:"isActive"`
		CanStream          *bool  `json:"canStream"`
		CanManagePlaylists *bool  `json:"canManagePlaylists"`
		CanDownload        *bool  `json:"canDownload"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Username = strings.TrimSpace(req.Username)
	if len(req.Username) < 2 {
		writeError(w, http.StatusBadRequest, "username must be at least 2 characters")
		return
	}
	if err := auth.ValidatePasswordPolicy(req.Password); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	canStream := true
	if req.CanStream != nil {
		canStream = *req.CanStream
	}
	canPlaylists := true
	if req.CanManagePlaylists != nil {
		canPlaylists = *req.CanManagePlaylists
	}
	canDownload := true
	if req.CanDownload != nil {
		canDownload = *req.CanDownload
	}

	user, err := s.db.CreateUserWithAccess(db.CreateUserParams{
		Username:           req.Username,
		DisplayName:        req.DisplayName,
		PasswordHash:       hash,
		Role:               req.Role,
		IsActive:           isActive,
		CanStream:          canStream,
		CanManagePlaylists: canPlaylists,
		CanDownload:        canDownload,
	})
	if err != nil {
		writeError(w, http.StatusConflict, "username already exists")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": user})
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	targetID := r.PathValue("id")
	var req struct {
		DisplayName        string `json:"displayName"`
		Role               string `json:"role"`
		IsActive           bool   `json:"isActive"`
		CanStream          bool   `json:"canStream"`
		CanManagePlaylists bool   `json:"canManagePlaylists"`
		CanDownload        bool   `json:"canDownload"`
		NewPassword        string `json:"newPassword"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var pwHash string
	if strings.TrimSpace(req.NewPassword) != "" {
		if err := auth.ValidatePasswordPolicy(req.NewPassword); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		h, err := auth.HashPassword(req.NewPassword)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to hash password")
			return
		}
		pwHash = h
	}

	updated, err := s.db.UpdateUserAccess(targetID, db.UpdateUserParams{
		DisplayName:        req.DisplayName,
		Role:               req.Role,
		IsActive:           req.IsActive,
		CanStream:          req.CanStream,
		CanManagePlaylists: req.CanManagePlaylists,
		CanDownload:        req.CanDownload,
		NewPasswordHash:    pwHash,
	})
	if err == sql.ErrNoRows {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": updated})
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	targetID := r.PathValue("id")
	if targetID == userFrom(r).ID {
		writeError(w, http.StatusBadRequest, "you cannot delete your own account")
		return
	}
	if err := s.db.DeleteUser(targetID); err != nil {
		if err == sql.ErrNoRows {
			writeError(w, http.StatusNotFound, "user not found")
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleResetUser2FA(w http.ResponseWriter, r *http.Request) {
	targetID := r.PathValue("id")
	if _, err := s.db.GetUserByID(targetID); err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if err := s.db.DisableTOTP(targetID, true); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reset 2FA")
		return
	}
	updated, _ := s.db.GetUserByID(targetID)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "user": updated})
}

func (s *Server) handleRevokeUserSessions(w http.ResponseWriter, r *http.Request) {
	targetID := r.PathValue("id")
	if _, err := s.db.RevokeUserSessions(targetID); err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
