package tenant

import (
	"force-sales/internal/auth"
	"force-sales/internal/httpx"
	"net"
	"net/http"
	"strings"
)

type Lookup interface {
	GetByID(string) (Context, error)
	GetBySubdomain(string) (Context, error)
}

func Resolver(lookup Lookup) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id, ok := auth.IdentityFromContext(r.Context())
			if !ok {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized", "Authentication required")
				return
			}
			tenant, err := lookup.GetByID(id.TenantID)
			if err != nil {
				httpx.WriteError(w, http.StatusForbidden, "tenant_unavailable", "Tenant unavailable")
				return
			}
			host := r.Host
			if h, _, e := net.SplitHostPort(host); e == nil {
				host = h
			}
			labels := strings.Split(host, ".")
			// A three-or-more-label hostname is treated as tenant-specific (tenant.example.com).
			if len(labels) >= 3 {
				byHost, e := lookup.GetBySubdomain(labels[0])
				if e != nil || byHost.ID != tenant.ID {
					httpx.WriteError(w, http.StatusForbidden, "tenant_mismatch", "Tenant context mismatch")
					return
				}
			}
			if tenant.Status != "ACTIVE" {
				httpx.WriteError(w, http.StatusForbidden, "tenant_suspended", "Tenant is not active")
				return
			}
			next.ServeHTTP(w, r.WithContext(WithContext(r.Context(), tenant)))
		})
	}
}
