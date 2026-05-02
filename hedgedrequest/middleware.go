package hedgedrequest

import (
	"context"
	flowguard "github.com/PlatformCore/engine-core/resilience/hedged_request"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Hedger  *flowguard.HedgedRequest
	Config  flowguard.HedgedRequestConfig
	Enabled bool
}

func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	var h *flowguard.HedgedRequest
	if o.Hedger != nil {
		h = o.Hedger
	} else {
		h = flowguard.NewHedgedRequest(o.Config)
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if !o.Enabled {
				return next(ctx)
			}
			_, err := h.Do(ctx.Context, func(_ctx context.Context) (any, error) { cpy := *ctx; cpy.Context = _ctx; return nil, next(&cpy) })
			return err
		}
	}
}
func Default() core.Middleware { return Middleware(&Options{Enabled: false}) }

