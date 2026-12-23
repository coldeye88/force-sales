package tenant

import "context"

type contextKey struct{}

// Context carries the tenant identity validated for a request.
type Context struct {
	ID        string
	Status    string
	Subdomain string
}

func WithContext(ctx context.Context, tenant Context) context.Context {
	return context.WithValue(ctx, contextKey{}, tenant)
}

func FromContext(ctx context.Context) (Context, bool) {
	tenant, ok := ctx.Value(contextKey{}).(Context)
	return tenant, ok
}
