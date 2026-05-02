package ratelimit

import "github.com/PlatformCore/engine-core/transport/core"

// HTTP returns rate-limit middleware for HTTP transport.
func HTTP(opts Options) core.Middleware { return Middleware(opts) }

// GRPC returns rate-limit middleware for gRPC transport.
func GRPC(opts Options) core.Middleware { return Middleware(opts) }

// NATS returns rate-limit middleware for NATS transport.
func NATS(opts Options) core.Middleware { return Middleware(opts) }

// Kafka returns rate-limit middleware for Kafka transport.
func Kafka(opts Options) core.Middleware { return Middleware(opts) }

// MQTT returns rate-limit middleware for MQTT transport.
func MQTT(opts Options) core.Middleware { return Middleware(opts) }

// Redis returns rate-limit middleware for Redis transport.
func Redis(opts Options) core.Middleware { return Middleware(opts) }

