package bulkhead

import (
	bulk "github.com/PlatformCore/engine-core/resilience/bulkhead"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Bulkhead *bulk.Bulkhead
	FailOpen bool
}

// Middleware limits concurrent in-flight requests/events using the shared
// bulkhead engine. It prevents one route/subject/downstream from exhausting the service.
func Middleware(opts Options) core.Middleware {
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if opts.Bulkhead == nil {
				return next(ctx)
			}
			token, err := opts.Bulkhead.Acquire(ctx.Context)
			if err != nil {
				if opts.FailOpen {
					return next(ctx)
				}
				return core.Wrap("BULKHEAD_REJECTED", "bulkhead rejected request", 503, err)
			}
			defer token.Release()
			return next(ctx)
		}
	}
}

