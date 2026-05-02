package cors

import (
	"github.com/PlatformCore/engine-core/transport/core"
	"strings"
)

type Options struct {
	AllowOrigins     []string
	AllowMethods     []string
	AllowHeaders     []string
	ExposeHeaders    []string
	AllowCredentials bool
	MaxAge           string
}

func join(v []string, def string) string {
	if len(v) == 0 {
		return def
	}
	return strings.Join(v, ", ")
}
func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			err := next(ctx)
			if ctx.Response != nil {
				ctx.Response.Header("access-control-allow-origin", join(o.AllowOrigins, "*"))
				ctx.Response.Header("access-control-allow-methods", join(o.AllowMethods, "GET, POST, PUT, PATCH, DELETE, OPTIONS"))
				ctx.Response.Header("access-control-allow-headers", join(o.AllowHeaders, "authorization, content-type, x-request-id, x-tenant-id"))
				if len(o.ExposeHeaders) > 0 {
					ctx.Response.Header("access-control-expose-headers", strings.Join(o.ExposeHeaders, ", "))
				}
				if o.AllowCredentials {
					ctx.Response.Header("access-control-allow-credentials", "true")
				}
				if o.MaxAge != "" {
					ctx.Response.Header("access-control-max-age", o.MaxAge)
				}
			}
			return err
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

