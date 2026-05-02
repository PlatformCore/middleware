package loadshedding

import (
	"time"

	shedder "github.com/PlatformCore/engine-core/resilience/load_shedder"
	"github.com/PlatformCore/engine-core/transport/core"
)

type PriorityFunc func(*core.Context) int

type Options struct {
	Shedder  *shedder.LoadShedder
	Priority PriorityFunc
	FailOpen bool
}

func defaultPriority(*core.Context) int { return 0 }

// Middleware rejects requests/events when the shared load-shedder engine says
// the service is overloaded. It records request latency back into the engine.
func Middleware(opts Options) core.Middleware {
	if opts.Priority == nil {
		opts.Priority = defaultPriority
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if opts.Shedder == nil {
				return next(ctx)
			}
			started := time.Now()
			if err := opts.Shedder.Allow(ctx.Context, opts.Priority(ctx)); err != nil {
				if opts.FailOpen {
					return next(ctx)
				}
				return core.Wrap("LOAD_SHED", "request shed due to load", 503, err)
			}
			err := next(ctx)
			opts.Shedder.RecordLatency(time.Since(started))
			return err
		}
	}
}

