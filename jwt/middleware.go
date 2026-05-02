package jwt

import (
	jwtcore "github.com/PlatformCore/engine-core/security/jwt"
	"github.com/PlatformCore/engine-core/transport/core"
	"strings"
)

type Options struct {
	Verifier *jwtcore.Verifier
	Header   string
	Required bool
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
					return core.NewError("UNAUTHENTICATED", "missing bearer token", 401)
				}
				return next(ctx)
			}
			if o.Verifier == nil {
				claims, err := jwtcore.ParseUnverified(tok)
				if err != nil {
					return core.Wrap("UNAUTHENTICATED", "invalid jwt", 401, err)
				}
				if sub, ok := claims["sub"].(string); ok {
					ctx.UserID = sub
				}
				ctx.Set("jwt.claims", claims)
				return next(ctx)
			}
			claims, err := o.Verifier.VerifyAdvanced(tok)
			if err != nil {
				return core.Wrap("UNAUTHENTICATED", "invalid jwt", 401, err)
			}
			ctx.UserID = claims.Subject
			ctx.Set("jwt.claims", claims)
			if claims.Extra != nil {
				if tid := claims.Extra["tenant_id"]; tid != "" {
					ctx.TenantID = tid
				}
			}
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(&Options{Required: false}) }

