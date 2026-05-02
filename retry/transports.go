package retry

import "github.com/PlatformCore/engine-core/transport/core"

// HTTP returns retry middleware for HTTP transport.
func HTTP(cfg Config) core.Middleware { return Middleware(cfg) }

// GRPC returns retry middleware for gRPC transport.
func GRPC(cfg Config) core.Middleware { return Middleware(cfg) }

// NATS returns retry middleware for NATS transport.
func NATS(cfg Config) core.Middleware { return Middleware(cfg) }

// Kafka returns retry middleware for Kafka transport.
func Kafka(cfg Config) core.Middleware { return Middleware(cfg) }

// MQTT returns retry middleware for MQTT transport.
func MQTT(cfg Config) core.Middleware { return Middleware(cfg) }

// Redis returns retry middleware for Redis transport.
func Redis(cfg Config) core.Middleware { return Middleware(cfg) }

