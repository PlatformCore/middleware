package congestioncontrol

import (
	flowguard "github.com/PlatformCore/engine-core/resilience/congestion_control"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Controller *flowguard.CongestionController
	Config     flowguard.CongestionConfig
}

func Middleware(opts *Options) core.Middleware {
	var c *flowguard.CongestionController
	if opts != nil && opts.Controller != nil {
		c = opts.Controller
	} else {
		var cfg flowguard.CongestionConfig
		if opts != nil {
			cfg = opts.Config
		}
		c = flowguard.NewCongestionController(cfg)
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			tok, err := c.Acquire(ctx.Context)
			if err != nil {
				return core.Wrap("CONGESTION_LIMIT", "congestion limit reached", 429, err)
			}
			success := false
			defer func() { tok.Release(success) }()
			err = next(ctx)
			success = err == nil
			return err
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

