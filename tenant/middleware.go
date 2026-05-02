package tenant

import (
	tenantcore "github.com/PlatformCore/engine-core/tenant"
	"github.com/PlatformCore/engine-core/transport/core"
)

type Options struct {
	Header       string
	Required     bool
	PlanHeader   string
	RegionHeader string
}

func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	if o.Header == "" {
		o.Header = core.HeaderTenantID
	}
	if o.PlanHeader == "" {
		o.PlanHeader = "x-tenant-plan"
	}
	if o.RegionHeader == "" {
		o.RegionHeader = "x-tenant-region"
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			id := ctx.TenantID
			if id == "" {
				id = ctx.Metadata.Get(o.Header)
			}
			if id == "" && ctx.Request != nil {
				id = ctx.Request.Metadata.Get(o.Header)
			}
			if id == "" && o.Required {
				return core.NewError("TENANT_REQUIRED", "tenant id is required", 400)
			}
			if id != "" {
				ctx.TenantID = id
				ctx.Context = tenantcore.WithTenant(ctx.Context, tenantcore.Tenant{ID: id, Plan: ctx.Metadata.Get(o.PlanHeader), Region: ctx.Metadata.Get(o.RegionHeader)})
				ctx.WithMetadata(o.Header, id)
			}
			return next(ctx)
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

