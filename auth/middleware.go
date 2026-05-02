package auth

import (
	security "github.com/PlatformCore/engine-core/security"
	"github.com/PlatformCore/engine-core/transport/core"
	"strings"
)

type Options struct {
	TokenManager *security.TokenManager
	Header       string
	Required     bool
}

func bearer(raw string) string {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(raw), "bearer ") {
		return strings.TrimSpace(raw[7:])
	}
	return raw
}
func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	if o.Header == "" {
		o.Header = "authorization"
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			tok := bearer(ctx.Metadata.Get(o.Header))
			if tok == "" && ctx.Request != nil {
				tok = bearer(ctx.Request.Metadata.Get(o.Header))
			}
			if tok == "" {
				if o.Required {
					return core.NewError("UNAUTHENTICATED", "missing token", 401)
				}
				return next(ctx)
			}
			if o.TokenManager == nil {
				return core.NewError("UNAUTHENTICATED", "auth token manager is not configured", 401)
			}
			claims, err := o.TokenManager.Validate(tok)
			if err != nil {
				return core.Wrap("UNAUTHENTICATED", "invalid token", 401, err)
			}
			ctx.UserID = claims.UserID
			if ctx.UserID == "" {
				ctx.UserID = claims.Subject
			}
			ctx.TenantID = claims.TenantID
			ctx.Set("auth.claims", claims)
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

