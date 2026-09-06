package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateAndParseJWT(t *testing.T) {
	secret := "test-secret-that-is-sufficiently-long-32chars"

	token, err := GenerateJWT(secret, "admin")
	if err != nil {
		t.Fatalf("GenerateJWT failed: %v", err)
	}

	claims, err := ParseJWT(secret, token)
	if err != nil {
		t.Fatalf("ParseJWT failed: %v", err)
	}
	if claims.Username != "admin" {
		t.Errorf("expected username admin, got %q", claims.Username)
	}
	if claims.Role != RoleAdmin {
		t.Errorf("expected role %q, got %q", RoleAdmin, claims.Role)
	}
	if claims.Issuer != TokenIssuer {
		t.Errorf("expected issuer %q, got %q", TokenIssuer, claims.Issuer)
	}

	// Wrong secret must fail
	if _, err := ParseJWT("wrong-secret", token); err == nil {
		t.Fatal("expected error with wrong secret")
	}

	// Wrong signing algorithm (HS512 instead of HS256) must fail
	hs512Token := jwt.NewWithClaims(jwt.SigningMethodHS512, Claims{
		Username: "admin",
		Role:     RoleAdmin,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    TokenIssuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	signedHS512, _ := hs512Token.SignedString([]byte(secret))
	if _, err := ParseJWT(secret, signedHS512); err == nil {
		t.Fatal("expected error for HS512 token")
	}

	// Missing issuer or wrong role must fail
	badRoleToken := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Username: "guest",
		Role:     "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    TokenIssuer,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	signedBadRole, _ := badRoleToken.SignedString([]byte(secret))
	if _, err := ParseJWT(secret, signedBadRole); err == nil {
		t.Fatal("expected error for non-admin role")
	}
}
