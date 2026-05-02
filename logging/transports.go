package logging

import "github.com/PlatformCore/engine-core/transport/core"

func fromOptions(opts ...*Options) core.Middleware {
	if len(opts) > 0 {
		return Middleware(opts[0])
	}
	return Middleware(nil)
}

// HTTP returns logging middleware for HTTP transport.
func HTTP(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// GRPC returns logging middleware for gRPC transport.
func GRPC(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// NATS returns logging middleware for NATS transport.
func NATS(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// Kafka returns logging middleware for Kafka transport.
func Kafka(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// MQTT returns logging middleware for MQTT transport.
func MQTT(opts ...*Options) core.Middleware { return fromOptions(opts...) }

// Redis returns logging middleware for Redis transport.
func Redis(opts ...*Options) core.Middleware { return fromOptions(opts...) }

