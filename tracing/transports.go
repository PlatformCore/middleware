package tracing

import "github.com/PlatformCore/engine-core/transport/core"

// HTTP returns tracing middleware for HTTP transport.
func HTTP(t ...MiddlewareTracer) core.Middleware { return Middleware(first(t...)) }

// GRPC returns tracing middleware for gRPC transport.
func GRPC(t ...MiddlewareTracer) core.Middleware { return Middleware(first(t...)) }

// NATS returns tracing middleware for NATS transport.
func NATS(t ...MiddlewareTracer) core.Middleware { return Middleware(first(t...)) }

// Kafka returns tracing middleware for Kafka transport.
func Kafka(t ...MiddlewareTracer) core.Middleware { return Middleware(first(t...)) }

// KAFKA is kept as a source-compatible alias for existing callers.
func KAFKA(t ...MiddlewareTracer) core.Middleware { return Kafka(t...) }

// MQTT returns tracing middleware for MQTT transport.
func MQTT(t ...MiddlewareTracer) core.Middleware { return Middleware(first(t...)) }

// Redis returns tracing middleware for Redis transport.
func Redis(t ...MiddlewareTracer) core.Middleware { return Middleware(first(t...)) }

// REDIS is kept as a source-compatible alias for existing callers.
func REDIS(t ...MiddlewareTracer) core.Middleware { return Redis(t...) }

func first(t ...MiddlewareTracer) MiddlewareTracer {
	if len(t) == 0 {
		return nil
	}
	return t[0]
}

