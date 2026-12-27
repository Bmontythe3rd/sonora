package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
)

const userSelectCols = `
	id, username, display_name, password_hash, is_admin, role,
	is_active, can_stream, can_manage_playlists, can_download,
	totp_enabled, totp_secret, totp_pending_secret, totp_recovery_hashes, totp_last_step,
	token_version, last_login_at, created_at
`

func scanUser(scanner interface{ Scan(dest ...any) error }) (*User, error) {
	var u User
	var isAdm, isAct, canStr, canPl, canDl, totpEn int
	err := scanner.Scan(
		&u.ID, &u.Username, &u.DisplayName, &u.PasswordHash, &isAdm, &u.Role,
		&isAct, &canStr, &canPl, &canDl,
		&totpEn, &u.TOTPSecret, &u.TOTPPendingSecret, &u.TOTPRecoveryHashes, &u.TOTPLastStep,
		&u.TokenVersion, &u.LastLoginAt, &u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	u.IsAdmin = isAdm != 0 || u.Role == "admin"
	u.IsActive = isAct != 0
	u.CanStream = canStr != 0
	u.CanManagePlaylists = canPl != 0
	u.CanDownload = canDl != 0
	u.TOTPEnabled = totpEn != 0
	if u.Role == "" {
		if u.IsAdmin {
			u.Role = "admin"
		} else {
			u.Role = "listener"
		}
	}
	return &u, nil
}

func NormalizeRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "admin":
		return "admin"
	case "curator":
		return "curator"
	default:
		return "listener"
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

type CreateUserParams struct {
	Username           string
	DisplayName        string
	PasswordHash       string
	Role               string
	IsActive           bool
	CanStream          bool
	CanManagePlaylists bool
	CanDownload        bool
}

func (d *DB) CreateUserWithAccess(p CreateUserParams) (*User, error) {
	role := NormalizeRole(p.Role)
	isAdmin := role == "admin"
	u := &User{
		ID:                 NewID(),
		Username:           strings.TrimSpace(p.Username),
		DisplayName:        strings.TrimSpace(p.DisplayName),
		PasswordHash:       p.PasswordHash,
		IsAdmin:            isAdmin,
		Role:               role,
		IsActive:           p.IsActive,
		CanStream:          p.CanStream,
		CanManagePlaylists: p.CanManagePlaylists,
		CanDownload:        p.CanDownload,
		TokenVersion:       1,
		CreatedAt:          NowUnix(),
	}
	if u.DisplayName == "" {
		u.DisplayName = u.Username
	}
	_, err := d.Exec(
		`INSERT INTO users (
			id, username, display_name, password_hash, is_admin, role,
			is_active, can_stream, can_manage_playlists, can_download,
			token_version, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)`,
		u.ID, u.Username, u.DisplayName, u.PasswordHash, boolInt(u.IsAdmin), u.Role,
		boolInt(u.IsActive), boolInt(u.CanStream), boolInt(u.CanManagePlaylists), boolInt(u.CanDownload),
		u.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (d *DB) ListUsers() ([]User, error) {
	rows, err := d.Query(`SELECT ` + userSelectCols + ` FROM users ORDER BY is_admin DESC, created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	return users, rows.Err()
}

func (d *DB) ActiveAdminCount() (int, error) {
	var n int
	err := d.QueryRow(`SELECT COUNT(*) FROM users WHERE (is_admin = 1 OR role = 'admin') AND is_active = 1`).Scan(&n)
	return n, err
}

type UpdateUserParams struct {
	DisplayName        string
	Role               string
	IsActive           bool
	CanStream          bool
	CanManagePlaylists bool
	CanDownload        bool
	NewPasswordHash    string
}

func (d *DB) UpdateUserAccess(id string, p UpdateUserParams) (*User, error) {
	existing, err := d.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	role := NormalizeRole(p.Role)
	isAdmin := role == "admin"

	// Guard against locking out the last active admin
	if existing.IsAdmin && existing.IsActive && (!isAdmin || !p.IsActive) {
		cnt, err := d.ActiveAdminCount()
		if err == nil && cnt <= 1 {
			return nil, fmt.Errorf("cannot demote or suspend the last active admin")
		}
	}

	displayName := strings.TrimSpace(p.DisplayName)
	if displayName == "" {
		displayName = existing.DisplayName
	}

	bumpVersion := !p.IsActive || p.NewPasswordHash != ""
	nextVer := existing.TokenVersion
	if bumpVersion {
		nextVer++
	}

	pwHash := existing.PasswordHash
	if p.NewPasswordHash != "" {
		pwHash = p.NewPasswordHash
	}

	_, err = d.Exec(`
		UPDATE users SET
			display_name = ?,
			role = ?,
			is_admin = ?,
			is_active = ?,
			can_stream = ?,
			can_manage_playlists = ?,
			can_download = ?,
			password_hash = ?,
			token_version = ?
		WHERE id = ?`,
		displayName, role, boolInt(isAdmin), boolInt(p.IsActive),
		boolInt(p.CanStream), boolInt(p.CanManagePlaylists), boolInt(p.CanDownload),
		pwHash, nextVer, id,
	)
	if err != nil {
		return nil, err
	}
	return d.GetUserByID(id)
}

func (d *DB) DeleteUser(id string) error {
	existing, err := d.GetUserByID(id)
	if err != nil {
		return err
	}
	if existing.IsAdmin && existing.IsActive {
		cnt, err := d.ActiveAdminCount()
		if err == nil && cnt <= 1 {
			return fmt.Errorf("cannot delete the last active admin")
		}
	}
	res, err := d.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (d *DB) RevokeUserSessions(id string) (int, error) {
	_, err := d.Exec(`UPDATE users SET token_version = token_version + 1 WHERE id = ?`, id)
	if err != nil {
		return 0, err
	}
	u, err := d.GetUserByID(id)
	if err != nil {
		return 0, err
	}
	return u.TokenVersion, nil
}

func (d *DB) UpdatePassword(id, passwordHash string) (int, error) {
	_, err := d.Exec(`UPDATE users SET password_hash = ?, token_version = token_version + 1 WHERE id = ?`, passwordHash, id)
	if err != nil {
		return 0, err
	}
	u, err := d.GetUserByID(id)
	if err != nil {
		return 0, err
	}
	return u.TokenVersion, nil
}

func (d *DB) RecordLogin(id string) {
	_, _ = d.Exec(`UPDATE users SET last_login_at = ? WHERE id = ?`, NowUnix(), id)
}

// --- TOTP 2FA Persistence ---

func (d *DB) SavePendingTOTPSecret(userID, secret string) error {
	_, err := d.Exec(`UPDATE users SET totp_pending_secret = ? WHERE id = ?`, secret, userID)
	return err
}

func (d *DB) EnableTOTP(userID, encryptedSecret string, recoveryHashes []string, lastStep int64) error {
	raw, err := json.Marshal(recoveryHashes)
	if err != nil {
		return err
	}
	_, err = d.Exec(
		`UPDATE users SET totp_enabled = 1, totp_secret = ?, totp_pending_secret = '', totp_recovery_hashes = ?, totp_last_step = ? WHERE id = ?`,
		encryptedSecret, string(raw), lastStep, userID,
	)
	return err
}

func (d *DB) UpdateTOTPLastStep(userID string, step int64) {
	_, _ = d.Exec(`UPDATE users SET totp_last_step = ? WHERE id = ? AND totp_last_step < ?`, step, userID, step)
}

func (d *DB) DisableTOTP(userID string, bumpSessions bool) error {
	if bumpSessions {
		_, err := d.Exec(
			`UPDATE users SET totp_enabled = 0, totp_secret = '', totp_pending_secret = '', totp_recovery_hashes = '', totp_last_step = 0, token_version = token_version + 1 WHERE id = ?`,
			userID,
		)
		return err
	}
	_, err := d.Exec(
		`UPDATE users SET totp_enabled = 0, totp_secret = '', totp_pending_secret = '', totp_recovery_hashes = '', totp_last_step = 0 WHERE id = ?`,
		userID,
	)
	return err
}

func (d *DB) GetTOTPRecoveryHashes(user *User) []string {
	if user == nil || user.TOTPRecoveryHashes == "" {
		return nil
	}
	var list []string
	_ = json.Unmarshal([]byte(user.TOTPRecoveryHashes), &list)
	return list
}

func (d *DB) SaveTOTPRecoveryHashes(userID string, hashes []string) error {
	raw, err := json.Marshal(hashes)
	if err != nil {
		return err
	}
	_, err = d.Exec(`UPDATE users SET totp_recovery_hashes = ? WHERE id = ?`, string(raw), userID)
	return err
}
