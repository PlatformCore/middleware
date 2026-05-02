package circuitbreaker

import (
	breaker "github.com/PlatformCore/engine-core/resilience/circuitbreaker"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Breaker  *breaker.Breaker
	FailOpen bool
}

// Middleware protects a request/event pipeline with the shared circuit breaker engine.
func Middleware(opts Options) core.Middleware {
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if opts.Breaker == nil {
				return next(ctx)
			}
			if err := opts.Breaker.Allow(); err != nil {
				if opts.FailOpen {
					return next(ctx)
				}
				return core.Wrap("CIRCUIT_OPEN", "circuit breaker is open", 503, err)
			}
			err := next(ctx)
			if err != nil {
				opts.Breaker.RecordFailure(err)
			} else {
				opts.Breaker.RecordSuccess()
			}
			return err
		}
	}
}

