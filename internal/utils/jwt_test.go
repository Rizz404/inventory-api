package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func setSecrets(t *testing.T, access, refresh string) {
	t.Helper()
	t.Setenv("JWT_ACCESS_SECRET", access)
	t.Setenv("JWT_REFRESH_SECRET", refresh)
}

func sign(t *testing.T, claims jwt.Claims, key string) string {
	t.Helper()
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(key))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSecretsReadAtCallTime(t *testing.T) {
	// * Regression: secrets used to be captured at package init (before .env load) and ended up empty
	setSecrets(t, "", "")
	if err := ValidateJWTSecrets(); err == nil {
		t.Fatal("expected error for missing secrets")
	}
	if _, err := CreateAccessToken(&CreateJWTPayload{IDUser: "u1", Role: "Admin"}); err == nil {
		t.Fatal("must refuse to sign with an empty key")
	}

	setSecrets(t, "access-secret", "refresh-secret")
	if err := ValidateJWTSecrets(); err != nil {
		t.Fatal(err)
	}
	tok, err := CreateAccessToken(&CreateJWTPayload{IDUser: "u1", Role: "Admin", IsActive: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateAccessToken(tok); err != nil {
		t.Fatalf("valid access token rejected: %v", err)
	}
}

func TestEmptyKeyForgeryRejected(t *testing.T) {
	setSecrets(t, "access-secret", "refresh-secret")
	forged := sign(t, jwt.MapClaims{"id_user": "u1", "role": "Admin", "exp": time.Now().Add(time.Hour).Unix()}, "")
	if _, err := ValidateAccessToken(forged); err == nil {
		t.Fatal("token signed with empty key must be rejected")
	}
}

func TestTokenTypeSeparation(t *testing.T) {
	// * Same secret for both on purpose: type checks must still keep the tokens apart
	setSecrets(t, "same-secret", "same-secret")
	access, _ := CreateAccessToken(&CreateJWTPayload{IDUser: "u1", Role: "Employee", IsActive: true})
	refresh, _ := CreateRefreshToken("u1")

	if _, err := ValidateAccessToken(refresh); err == nil {
		t.Error("refresh token accepted as access token")
	}
	if _, err := ValidateRefreshToken(access); err == nil {
		t.Error("access token accepted as refresh token")
	}
	if _, err := ValidateRefreshToken(refresh); err != nil {
		t.Errorf("refresh token rejected: %v", err)
	}

	// * Legacy tokens (no typ claim) issued before this change keep working by shape
	exp := time.Now().Add(time.Hour).Unix()
	legacyAccess := sign(t, jwt.MapClaims{"id_user": "u1", "role": "Admin", "exp": exp}, "same-secret")
	legacyRefresh := sign(t, jwt.MapClaims{"id_user": "u1", "exp": exp}, "same-secret")
	if _, err := ValidateAccessToken(legacyAccess); err != nil {
		t.Errorf("legacy access token rejected: %v", err)
	}
	if _, err := ValidateAccessToken(legacyRefresh); err == nil {
		t.Error("legacy refresh token accepted as access token")
	}
	if _, err := ValidateRefreshToken(legacyRefresh); err != nil {
		t.Errorf("legacy refresh token rejected: %v", err)
	}
}

func TestTokenRequiresExpiryAndHS256(t *testing.T) {
	setSecrets(t, "access-secret", "refresh-secret")
	noExp := sign(t, jwt.MapClaims{"id_user": "u1", "role": "Admin", "typ": "access"}, "access-secret")
	if _, err := ValidateAccessToken(noExp); err == nil {
		t.Error("token without exp accepted")
	}
	hs512, _ := jwt.NewWithClaims(jwt.SigningMethodHS512, jwt.MapClaims{"id_user": "u1", "role": "Admin", "exp": time.Now().Add(time.Hour).Unix()}).SignedString([]byte("access-secret"))
	if _, err := ValidateAccessToken(hs512); err == nil {
		t.Error("non-HS256 token accepted")
	}
}
