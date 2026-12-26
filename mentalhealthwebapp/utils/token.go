package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

const (
	AccessToken  = "access"
	RefreshToken = "refresh"

	AccessTokenTTL  = 30 * time.Minute
	RefreshTokenTTL = 7 * 24 * time.Hour
)

// TokenPair represents access and refresh tokens
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64 // Access token lifetime in seconds
}

var jwtSecret []byte

// InitJWTSecret reads JWT_SECRET. Without one it generates a random secret, so
// the app never signs tokens with a value that is published in the code. Users
// then have to log in again after a restart.
func InitJWTSecret() error {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		if os.Getenv("ENV") == "production" {
			return errors.New("JWT_SECRET is required when ENV=production")
		}
		random, err := randomHex(32)
		if err != nil {
			return err
		}
		log.Println("JWT_SECRET is not set. Using a random one until the next restart.")
		secret = random
	}
	if len(secret) < 32 {
		return errors.New("JWT_SECRET must be at least 32 characters long")
	}
	jwtSecret = []byte(secret)
	return nil
}

// JWTSecret returns the key set by InitJWTSecret.
func JWTSecret() []byte {
	if len(jwtSecret) == 0 {
		panic("InitJWTSecret has not been called")
	}
	return jwtSecret
}

// GenerateTokenPair creates both access and refresh tokens
func GenerateTokenPair(userID int) (*TokenPair, error) {
	access, err := newToken(userID, AccessToken, AccessTokenTTL)
	if err != nil {
		return nil, err
	}
	refresh, err := newToken(userID, RefreshToken, RefreshTokenTTL)
	if err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(AccessTokenTTL.Seconds()),
	}, nil
}

func newToken(userID int, kind string, ttl time.Duration) (string, error) {
	// The random ID keeps two tokens issued in the same second different.
	// Their hashes are stored in a column that must be unique.
	id, err := randomHex(16)
	if err != nil {
		return "", err
	}
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID,
		"typ": kind,
		"jti": id,
		"iat": now.Unix(),
		"exp": now.Add(ttl).Unix(),
	}).SignedString(JWTSecret())
}

func randomHex(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// HashToken creates a SHA256 hash of a token for secure storage
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
