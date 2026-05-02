package recovery

import "github.com/PlatformCore/engine-core/transport/core"

// HTTP returns recovery middleware for HTTP transport.
func HTTP(opts ...Options) core.Middleware { return Middleware(opts...) }

// GRPC returns recovery middleware for gRPC transport.
func GRPC(opts ...Options) core.Middleware { return Middleware(opts...) }

// NATS returns recovery middleware for NATS transport.
func NATS(opts ...Options) core.Middleware { return Middleware(opts...) }

// Kafka returns recovery middleware for Kafka transport.
func Kafka(opts ...Options) core.Middleware { return Middleware(opts...) }

// KAFKA is kept as a source-compatible alias for existing callers.
func KAFKA(opts ...Options) core.Middleware { return Kafka(opts...) }

// MQTT returns recovery middleware for MQTT transport.
func MQTT(opts ...Options) core.Middleware { return Middleware(opts...) }

// Redis returns recovery middleware for Redis transport.
func Redis(opts ...Options) core.Middleware { return Middleware(opts...) }

// REDIS is kept as a source-compatible alias for existing callers.
func REDIS(opts ...Options) core.Middleware { return Redis(opts...) }

