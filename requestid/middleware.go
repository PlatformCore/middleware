package requestid

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Header    string
	Generator func() string
}

func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	if o.Header == "" {
		o.Header = core.HeaderRequestID
	}
	if o.Generator == nil {
		o.Generator = func() string {
			var b [16]byte
			if _, err := rand.Read(b[:]); err != nil {
				return "request-id-unavailable"
			}
			return hex.EncodeToString(b[:])
		}
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			id := ctx.RequestID
			if id == "" {
				id = ctx.Metadata.Get(o.Header)
			}
			if id == "" && ctx.Request != nil {
				id = ctx.Request.Metadata.Get(o.Header)
			}
			if id == "" {
				id = o.Generator()
			}
			ctx.RequestID = id
			ctx.WithMetadata(o.Header, id)
			if ctx.Response != nil {
				ctx.Response.Header(o.Header, id)
			}
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

