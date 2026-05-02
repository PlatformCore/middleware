package distributedratelimit

import (
	flowguard "github.com/PlatformCore/engine-core/resilience/distributed_rate_limit"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Limiter *flowguard.DistributedRateLimiter
	Wait    bool
}

func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if o.Limiter == nil {
				return next(ctx)
			}
			if o.Wait {
				if err := o.Limiter.Wait(ctx.Context); err != nil {
					return core.Wrap("RATE_LIMITED", "distributed rate limit exceeded", 429, err)
				}
			} else if !o.Limiter.Allow() {
				return core.NewError("RATE_LIMITED", "distributed rate limit exceeded", 429)
			}
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

