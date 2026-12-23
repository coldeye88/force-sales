package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const issuer = "crm-platform"
const audience = "crm-api"

type Claims struct {
	TenantID string `json:"tenant_id"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}
type TokenManager struct {
	key                   []byte
	accessTTL, refreshTTL time.Duration
}

func NewTokenManager(key []byte, accessTTL, refreshTTL time.Duration) (*TokenManager, error) {
	if len(key) < 32 {
		return nil, fmt.Errorf("JWT signing key must be at least 32 bytes")
	}
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}
	if refreshTTL <= 0 {
		refreshTTL = 7 * 24 * time.Hour
	}
	return &TokenManager{key: key, accessTTL: accessTTL, refreshTTL: refreshTTL}, nil
}
func (m *TokenManager) Issue(userID, tenantID, role string) (string, error) {
	now := time.Now()
	c := Claims{TenantID: tenantID, Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: userID, Issuer: issuer, Audience: jwt.ClaimStrings{audience}, ID: fmt.Sprintf("%d", now.UnixNano()), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL))}}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(m.key)
}
func (m *TokenManager) Parse(raw string) (*Claims, error) {
	claims := new(Claims)
	t, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return m.key, nil
	}, jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	if !t.Valid {
		return nil, fmt.Errorf("invalid token")
	}
	return claims, nil
}
func (m *TokenManager) AccessTTL() time.Duration  { return m.accessTTL }
func (m *TokenManager) RefreshTTL() time.Duration { return m.refreshTTL }
