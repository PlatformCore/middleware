package validation

import (
	"github.com/PlatformCore/engine-core/transport/core"
	"github.com/PlatformCore/engine-core/validation/schema"
)

type Options struct {
	Validator interface{ Validate(any) error }
	Select    func(*core.Context) any
}

func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	if o.Validator == nil {
		o.Validator = schema.NewEngine()
	}
	if o.Select == nil {
		o.Select = func(ctx *core.Context) any {
			if ctx.Request != nil && ctx.Request.Raw != nil {
				return ctx.Request.Raw
			}
			return nil
		}
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			v := o.Select(ctx)
			if v != nil {
				if err := o.Validator.Validate(v); err != nil {
					return core.Wrap("VALIDATION_FAILED", err.Error(), 400, err)
				}
			}
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

