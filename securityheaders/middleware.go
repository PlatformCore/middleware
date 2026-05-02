package securityheaders

import "github.com/PlatformCore/engine-core/transport/core"

type Options struct{ Headers map[string]string }

func defaultHeaders() map[string]string {
	return map[string]string{
		"x-content-type-options":       "nosniff",
		"x-frame-options":              "DENY",
		"referrer-policy":              "no-referrer",
		"cross-origin-opener-policy":   "same-origin",
		"cross-origin-resource-policy": "same-origin",
		"x-xss-protection":             "0",
	}
}

func Middleware(opts *Options) core.Middleware {
	headers := defaultHeaders()
	if opts != nil {
		for k, v := range opts.Headers {
			headers[k] = v
		}
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			err := next(ctx)
			if ctx.Response != nil {
				for k, v := range headers {
					ctx.Response.Header(k, v)
				}
			}
			return err
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

