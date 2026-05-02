package idempotency

import "github.com/PlatformCore/engine-core/transport/core"

// HTTP returns idempotency middleware for HTTP transport.
func HTTP(opts Options) core.Middleware { return Middleware(opts) }

// GRPC returns idempotency middleware for gRPC transport.
func GRPC(opts Options) core.Middleware { return Middleware(opts) }

// NATS returns idempotency middleware for NATS transport.
func NATS(opts Options) core.Middleware { return Middleware(opts) }

// Kafka returns idempotency middleware for Kafka transport.
func Kafka(opts Options) core.Middleware { return Middleware(opts) }

// MQTT returns idempotency middleware for MQTT transport.
func MQTT(opts Options) core.Middleware { return Middleware(opts) }

// Redis returns idempotency middleware for Redis transport.
func Redis(opts Options) core.Middleware { return Middleware(opts) }

