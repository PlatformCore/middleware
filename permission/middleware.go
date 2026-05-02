package permission

import (
	perm "github.com/PlatformCore/engine-core/security/permission"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Enforcer  *perm.Enforcer
	Resource  perm.Resource
	Action    perm.Action
	Principal func(*core.Context) *perm.Principal
	Required  bool
}

func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	if o.Principal == nil {
		o.Principal = func(ctx *core.Context) *perm.Principal {
			return &perm.Principal{ID: ctx.UserID, Type: "user", TenantID: ctx.TenantID}
		}
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			if o.Enforcer == nil {
				if o.Required {
					return core.NewError("PERMISSION_DENIED", "permission enforcer is not configured", 403)
				}
				return next(ctx)
			}
			res := o.Resource
			if res == "" && ctx.Request != nil {
				res = perm.Resource(ctx.Request.Path)
			}
			if res == "" {
				res = perm.Resource(ctx.Operation)
			}
			act := o.Action
			if act == "" && ctx.Request != nil {
				act = perm.Action(ctx.Request.Method)
			}
			if act == "" {
				act = perm.Action("execute")
			}
			err := o.Enforcer.Require(ctx.Context, perm.CheckRequest{Principal: o.Principal(ctx), Resource: res, Action: act, Context: map[string]string{"tenant_id": ctx.TenantID, "transport": ctx.Transport, "operation": ctx.Operation}})
			if err != nil {
				return core.Wrap("PERMISSION_DENIED", "permission denied", 403, err)
			}
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

