package backpressure

import (
	bp "github.com/PlatformCore/engine-core/resilience/backpressure"
	"github.com/PlatformCore/engine-core/transport/core"
)

type ItemFunc func(*core.Context) any

type Options struct {
	Controller *bp.BackpressureController[any]
	Item       ItemFunc
	FailOpen   bool
}

func defaultItem(ctx *core.Context) any { return ctx }

// Middleware offers each request/event to a shared backpressure controller before
// continuing. It is useful when the controller represents an in-process queue or
// pressure gate in front of an expensive handler.
func Middleware(opts Options) core.Middleware {
	if opts.Item == nil {
		opts.Item = defaultItem
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if opts.Controller == nil {
				return next(ctx)
			}
			if err := opts.Controller.Offer(ctx.Context, opts.Item(ctx)); err != nil {
				if opts.FailOpen {
					return next(ctx)
				}
				return core.Wrap("BACKPRESSURE", "backpressure rejected request", 503, err)
			}
			return next(ctx)
		}
	}
}

