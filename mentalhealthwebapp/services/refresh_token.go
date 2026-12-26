package services

import (
	"database/sql"
	"errors"
	"time"

	"github.com/leketech/mental-health-app/utils"
)

// ErrInvalidRefreshToken means the token is unknown, expired or already used.
var ErrInvalidRefreshToken = errors.New("invalid refresh token")

// RefreshTokenService handles refresh token operations
type RefreshTokenService struct {
	db *sql.DB
}

// NewRefreshTokenService creates a new refresh token service
func NewRefreshTokenService(db *sql.DB) *RefreshTokenService {
	return &RefreshTokenService{db: db}
}

// StoreRefreshToken stores the hash of a refresh token
func (s *RefreshTokenService) StoreRefreshToken(userID int, refreshToken string) error {
	_, err := s.db.Exec(
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)`,
		userID, utils.HashToken(refreshToken), time.Now().UTC().Add(utils.RefreshTokenTTL))
	return err
}

// UseRefreshToken revokes a valid refresh token and returns its user. Checking
// and revoking in one statement means that a token can only be used once, even
// by two requests at the same time.
func (s *RefreshTokenService) UseRefreshToken(refreshToken string) (int, error) {
	var userID int
	err := s.db.QueryRow(
		`UPDATE refresh_tokens SET revoked = TRUE, revoked_at = NOW() AT TIME ZONE 'UTC'
		 WHERE token_hash = $1 AND NOT revoked AND expires_at > NOW() AT TIME ZONE 'UTC'
		 RETURNING user_id`,
		utils.HashToken(refreshToken)).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrInvalidRefreshToken
	}
	return userID, err
}

// RevokeRefreshToken revokes one refresh token that belongs to the user
func (s *RefreshTokenService) RevokeRefreshToken(userID int, refreshToken string) error {
	_, err := s.db.Exec(
		`UPDATE refresh_tokens SET revoked = TRUE, revoked_at = NOW() AT TIME ZONE 'UTC'
		 WHERE token_hash = $1 AND user_id = $2 AND NOT revoked`,
		utils.HashToken(refreshToken), userID)
	return err
}

// RevokeAllUserTokens revokes all refresh tokens for a specific user
func (s *RefreshTokenService) RevokeAllUserTokens(userID int) error {
	_, err := s.db.Exec(
		`UPDATE refresh_tokens SET revoked = TRUE, revoked_at = NOW() AT TIME ZONE 'UTC'
		 WHERE user_id = $1 AND NOT revoked`, userID)
	return err
}

// BlacklistAccessToken stops an access token from working before it expires
func (s *RefreshTokenService) BlacklistAccessToken(accessToken string) error {
	_, err := s.db.Exec(
		`INSERT INTO blacklisted_tokens (token_hash, expires_at) VALUES ($1, $2)
		 ON CONFLICT (token_hash) DO NOTHING`,
		utils.HashToken(accessToken), time.Now().UTC().Add(utils.AccessTokenTTL))
	return err
}

// IsTokenBlacklisted checks if an access token was revoked by a logout
func (s *RefreshTokenService) IsTokenBlacklisted(accessToken string) (bool, error) {
	var found bool
	err := s.db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM blacklisted_tokens WHERE token_hash = $1)`,
		utils.HashToken(accessToken)).Scan(&found)
	return found, err
}
