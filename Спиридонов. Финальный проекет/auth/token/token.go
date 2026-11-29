// Package token issues and verifies short-lived HMAC-SHA256 access tokens.
package token

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const issuer = "cashcraft-auth"

type Claims struct {
	Subject   string `json:"sub"`
	Email     string `json:"email"`
	Issuer    string `json:"iss"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}
type header struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
}

func Issue(userID, email, secret string, ttl time.Duration) (string, time.Time, error) {
	if userID == "" || email == "" || len(secret) < 32 || ttl <= 0 {
		return "", time.Time{}, errors.New("invalid JWT configuration or subject")
	}
	now := time.Now().UTC()
	expires := now.Add(ttl)
	h, _ := json.Marshal(header{Algorithm: "HS256", Type: "JWT"})
	c, _ := json.Marshal(Claims{Subject: userID, Email: email, Issuer: issuer, IssuedAt: now.Unix(), ExpiresAt: expires.Unix()})
	unsigned := base64.RawURLEncoding.EncodeToString(h) + "." + base64.RawURLEncoding.EncodeToString(c)
	signature := sign(unsigned, secret)
	return unsigned + "." + base64.RawURLEncoding.EncodeToString(signature), expires, nil
}

func Verify(raw, secret string, now time.Time) (Claims, error) {
	var claims Claims
	if len(secret) < 32 {
		return claims, errors.New("JWT secret must contain at least 32 characters")
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return claims, errors.New("malformed bearer token")
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return claims, errors.New("malformed JWT header")
	}
	var h header
	if json.Unmarshal(headerBytes, &h) != nil || h.Algorithm != "HS256" || h.Type != "JWT" {
		return claims, errors.New("unsupported JWT header")
	}
	provided, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return claims, errors.New("malformed JWT signature")
	}
	expected := sign(parts[0]+"."+parts[1], secret)
	if !hmac.Equal(provided, expected) {
		return claims, errors.New("invalid JWT signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims, errors.New("malformed JWT payload")
	}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, errors.New("malformed JWT claims")
	}
	if claims.Subject == "" || claims.Email == "" || claims.Issuer != issuer {
		return Claims{}, errors.New("invalid JWT claims")
	}
	if now.Unix() >= claims.ExpiresAt {
		return Claims{}, errors.New("token expired")
	}
	if claims.IssuedAt > now.Add(time.Minute).Unix() {
		return Claims{}, errors.New("token issued in the future")
	}
	return claims, nil
}
func sign(value, secret string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(value))
	return mac.Sum(nil)
}
