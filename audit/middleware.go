package audit

import (
	auditcore "github.com/PlatformCore/engine-core/observability/audit"
	"github.com/PlatformCore/engine-core/transport/core"
	"time"
)

type Options struct {
	Auditor      *auditcore.Auditor
	Category     auditcore.Category
	Action       func(*core.Context) string
	ResourceType string
}

func Middleware(opts *Options) core.Middleware {
	var o Options
	if opts != nil {
		o = *opts
	}
	if o.Category == "" {
		o.Category = auditcore.CategoryAPICall
	}
	if o.Action == nil {
		o.Action = func(ctx *core.Context) string {
			if ctx.Operation != "" {
				return ctx.Operation
			}
			if ctx.Request != nil {
				return ctx.Request.Method + " " + ctx.Request.Path
			}
			return "request"
		}
	}
	return func(next core.Handler) core.Handler {
		return func(ctx *core.Context) error {
			start := time.Now()
			err := next(ctx)
			if o.Auditor != nil {
				out := auditcore.OutcomeSuccess
				if err != nil {
					out = auditcore.OutcomeFailure
				}
				b := o.Auditor.Event(o.Category, o.Action(ctx)).WithOutcome(out).WithTenant(ctx.TenantID, "").WithActor(auditcore.Actor{ID: ctx.UserID, Type: "user"}).WithRequest(&auditcore.RequestContext{Method: ctx.Request.Method, Path: ctx.Request.Path, StatusCode: ctx.Response.StatusCode, Latency: time.Since(start), TraceID: ctx.TraceID, Headers: map[string]string(ctx.Metadata)})
				if o.ResourceType != "" {
					b.WithResource(auditcore.Resource{Type: o.ResourceType, ID: ctx.Operation})
				}
				if err != nil {
					b.WithError("ERROR", err.Error())
				}
				_ = b.Send(ctx.Context)
			}
			return err
		}
	}
}
func Default() core.Middleware { return Middleware(nil) }

