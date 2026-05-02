package distributedratelimit

import "github.com/PlatformCore/engine-core/transport/core"

func fromOptions(opts ...*Options) core.Middleware {
	if len(opts) > 0 {
		return Middleware(opts[0])
	}
	return Middleware(nil)
}

func HTTP(opts ...*Options) core.Middleware  { return fromOptions(opts...) }
func GRPC(opts ...*Options) core.Middleware  { return fromOptions(opts...) }
func NATS(opts ...*Options) core.Middleware  { return fromOptions(opts...) }
func Kafka(opts ...*Options) core.Middleware { return fromOptions(opts...) }
func MQTT(opts ...*Options) core.Middleware  { return fromOptions(opts...) }
func Redis(opts ...*Options) core.Middleware { return fromOptions(opts...) }

