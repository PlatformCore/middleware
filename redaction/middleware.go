package redaction

import (
	redactor "github.com/PlatformCore/engine-core/security/redaction"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Redactor *redactor.Redactor
	Keys     []string
}

func makeRedactor(opts *Options) redactor.Redactor {
	if opts != nil && opts.Redactor != nil {
		return *opts.Redactor
	}
	if opts != nil && len(opts.Keys) > 0 {
		return redactor.New(opts.Keys...)
	}
	return redactor.New("authorization", "cookie", "token", "secret", "password", "api-key")
}
func Middleware(opts *Options) core.Middleware {
	r := makeRedactor(opts)
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			ctx.Metadata = core.Metadata(r.RedactMap(map[string]string(ctx.Metadata)))
			if ctx.Request != nil {
				ctx.Request.Metadata = core.Metadata(r.RedactMap(map[string]string(ctx.Request.Metadata)))
			}
			err := next(ctx)
			if ctx.Response != nil {
				ctx.Response.Metadata = core.Metadata(r.RedactMap(map[string]string(ctx.Response.Metadata)))
			}
			return err
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

