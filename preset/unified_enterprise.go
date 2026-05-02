package preset

import (
	"time"

	mididem "github.com/PlatformCore/engine-core/messaging/idempotency"
	"github.com/PlatformCore/middleware/chain"
	"github.com/PlatformCore/middleware/idempotency"
	"github.com/PlatformCore/middleware/logging"
	"github.com/PlatformCore/middleware/metrics"
	"github.com/PlatformCore/middleware/ratelimit"
	"github.com/PlatformCore/middleware/recovery"
	"github.com/PlatformCore/middleware/retry"
	"github.com/PlatformCore/middleware/timeout"
	obslog "github.com/PlatformCore/engine-core/observability/logging"
	rl "github.com/PlatformCore/engine-core/resilience/ratelimit"
	goretry "github.com/PlatformCore/engine-core/resilience/retry"
)

type EnterpriseOptions struct {
	Logger      obslog.Logger
	RateLimiter *rl.Limiter
	Idempotency *mididem.Manager
	Timeout     time.Duration
	Retry       goretry.Config
}

// UnifiedEnterprise is the recommended single middleware chain.
// It reuses the existing heavy engines instead of creating duplicate retry/logger/metrics/ratelimit logic.
func UnifiedEnterprise(opts EnterpriseOptions) *chain.Chain {
	if opts.Timeout == 0 {
		opts.Timeout = 30 * time.Second
	}
	if opts.Retry.MaxAttempts == 0 {
		opts.Retry = goretry.DefaultConfig()
	}
	c := chain.New("unified-enterprise")
	c.Use(
		recovery.Middleware(),
		logging.Middleware(&logging.Options{Logger: opts.Logger}),
		metrics.Middleware(nil),
		timeout.Middleware(opts.Timeout),
		retry.Middleware(opts.Retry),
	)
	if opts.RateLimiter != nil {
		c.Use(ratelimit.Middleware(ratelimit.Options{Limiter: opts.RateLimiter}))
	}
	if opts.Idempotency != nil {
		c.Use(idempotency.Middleware(idempotency.Options{Manager: opts.Idempotency}))
	}
	return c
}

