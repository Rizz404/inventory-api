package utils

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

var ErrJWTSecretMissing = errors.New("jwt secret is not configured")

// * Secrets are read on every use instead of at package init, because package-level
// * os.Getenv runs before main's init() loads .env and would silently yield an empty key.
func accessTokenSecret() []byte  { return []byte(os.Getenv("JWT_ACCESS_SECRET")) }
func refreshTokenSecret() []byte { return []byte(os.Getenv("JWT_REFRESH_SECRET")) }

// * ValidateJWTSecrets is called at startup so a missing secret fails fast instead of signing with an empty key
func ValidateJWTSecrets() error {
	if len(accessTokenSecret()) == 0 {
		return fmt.Errorf("JWT_ACCESS_SECRET: %w", ErrJWTSecretMissing)
	}
	if len(refreshTokenSecret()) == 0 {
		return fmt.Errorf("JWT_REFRESH_SECRET: %w", ErrJWTSecretMissing)
	}
	return nil
}

type JWTClaims struct {
	IDUser    string  `json:"id_user"`
	Name      *string `json:"name,omitempty"`
	Email     *string `json:"email,omitempty"`
	IsActive  *bool   `json:"is_active,omitempty"`
	Role      *string `json:"role,omitempty"`
	TokenType string  `json:"typ,omitempty"`
	jwt.RegisteredClaims
}

type CreateJWTPayload struct {
	IDUser   string
	Name     string
	Email    string
	Role     string
	IsActive bool
}

func signToken(claims *JWTClaims, secret []byte) (string, error) {
	if len(secret) == 0 {
		return "", ErrJWTSecretMissing
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
}

func CreateAccessToken(payload *CreateJWTPayload) (string, error) {
	now := time.Now().UTC()
	claims := &JWTClaims{
		IDUser:    payload.IDUser,
		Name:      &payload.Name,
		Email:     &payload.Email,
		Role:      &payload.Role,
		IsActive:  &payload.IsActive,
		TokenType: TokenTypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "rizz",
		},
	}
	return signToken(claims, accessTokenSecret())
}

func CreateRefreshToken(idUser string) (string, error) {
	now := time.Now().UTC()
	claims := &JWTClaims{
		IDUser:    idUser,
		TokenType: TokenTypeRefresh,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(30 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "rizz-app",
		},
	}
	return signToken(claims, refreshTokenSecret())
}

func ValidateToken(tokenString string, secretKey []byte) (*JWTClaims, error) {
	if len(secretKey) == 0 {
		return nil, ErrJWTSecretMissing
	}

	claims := &JWTClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return secretKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("token is not valid")
	}
	return claims, nil
}

// * ValidateAccessToken rejects refresh tokens. Tokens issued before the "typ" claim existed are
// * classified by shape: legacy refresh tokens never carried a role claim.
func ValidateAccessToken(tokenString string) (*JWTClaims, error) {
	claims, err := ValidateToken(tokenString, accessTokenSecret())
	if err != nil {
		return nil, err
	}
	if claims.TokenType == TokenTypeRefresh || (claims.TokenType == "" && claims.Role == nil) || claims.IDUser == "" {
		return nil, errors.New("not an access token")
	}
	return claims, nil
}

func ValidateRefreshToken(tokenString string) (*JWTClaims, error) {
	claims, err := ValidateToken(tokenString, refreshTokenSecret())
	if err != nil {
		return nil, err
	}
	if claims.TokenType == TokenTypeAccess || (claims.TokenType == "" && claims.Role != nil) || claims.IDUser == "" {
		return nil, errors.New("not a refresh token")
	}
	return claims, nil
}
