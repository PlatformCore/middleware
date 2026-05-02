package adaptive

import (
	"time"

	limiter "github.com/PlatformCore/engine-core/resilience/adaptive_limiter"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Limiter  *limiter.Limiter
	FailOpen bool
}

// Middleware applies adaptive concurrency control to a request/event pipeline.
func Middleware(opts Options) core.Middleware {
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if opts.Limiter == nil {
				return next(ctx)
			}
			started := time.Now()
			release, err := opts.Limiter.Acquire(ctx.Context)
			if err != nil {
				if opts.FailOpen {
					return next(ctx)
				}
				return core.Wrap("ADAPTIVE_LIMITED", "adaptive concurrency limit reached", 503, err)
			}
			handlerErr := next(ctx)
			release(limiter.Sample{Latency: time.Since(started), Success: handlerErr == nil})
			return handlerErr
		}
	}
}

