package metrics

import "github.com/PlatformCore/engine-core/transport/core"

func fromOptions(opts ...*Options) core.Middleware {
	if len(opts) > 0 {
		return Middleware(opts[0])
	}
	return Middleware(nil)
}

// HTTP returns metrics middleware for HTTP transport.
func HTTP(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// GRPC returns metrics middleware for gRPC transport.
func GRPC(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// NATS returns metrics middleware for NATS transport.
func NATS(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// Kafka returns metrics middleware for Kafka transport.
func Kafka(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// MQTT returns metrics middleware for MQTT transport.
func MQTT(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// Redis returns metrics middleware for Redis transport.
func Redis(opts ...*Options) core.Middleware { return fromOptions(opts...) }

