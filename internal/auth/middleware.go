package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
)

type identityKey struct{}
type Identity struct{ UserID, TenantID, Role string }

func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityKey{}, id)
}
func IdentityFromContext(ctx context.Context) (Identity, bool) {
	id, ok := ctx.Value(identityKey{}).(Identity)
	return id, ok
}
func writeAuthError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"code": "unauthorized", "message": message}})
}
func Middleware(tokens *TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				writeAuthError(w, "Bearer token required")
				return
			}
			c, err := tokens.Parse(strings.TrimPrefix(h, "Bearer "))
			if err != nil {
				writeAuthError(w, "Invalid access token")
				return
			}
			ctx := WithIdentity(r.Context(), Identity{UserID: c.Subject, TenantID: c.TenantID, Role: c.Role})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
