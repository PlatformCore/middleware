package sanitizer

import (
	sec "github.com/PlatformCore/engine-core/security/sanitizer"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	SanitizeMetadata bool
	SanitizePath     bool
}

func clean(s string) string {
	return sec.CollapseWhitespace(sec.TrimWhitespace(sec.RemoveNullBytes(sec.NormalizeUnicode(s))))
}
func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	} else {
		o.SanitizeMetadata = true
		o.SanitizePath = true
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if o.SanitizeMetadata {
				for k, v := range ctx.Metadata {
					ctx.Metadata.Set(k, clean(v))
				}
				if ctx.Request != nil {
					for k, v := range ctx.Request.Metadata {
						ctx.Request.Metadata.Set(k, clean(v))
					}
				}
			}
			if o.SanitizePath && ctx.Request != nil {
				ctx.Request.Path = sec.SanitizePath(ctx.Request.Path)
			}
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

