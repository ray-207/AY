package lib

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	AccessTokenTTL = 5 * time.Minute
	RefreshTokenTTL = 10 * 24 * time.Hour
)

func NewAccessToken(userID int64, secret []byte)(string, error){
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject: strconv.FormatInt(userID, 10),
		Issuer: "ay-user-service",
		IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(AccessTokenTTL)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func NewRefreshToken()(raw string, hash string, err error){
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil{
		return "", "", err 
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, HashRefreshToken(raw), nil
}