package timeout

import (
	"time"

	"github.com/PlatformCore/engine-core/transport/core"
)

// HTTP returns timeout middleware for HTTP transport.
func HTTP(d time.Duration) core.Middleware { return Middleware(d) }

// GRPC returns timeout middleware for gRPC transport.
func GRPC(d time.Duration) core.Middleware { return Middleware(d) }

// NATS returns timeout middleware for NATS transport.
func NATS(d time.Duration) core.Middleware { return Middleware(d) }

// Kafka returns timeout middleware for Kafka transport.
func Kafka(d time.Duration) core.Middleware { return Middleware(d) }

// MQTT returns timeout middleware for MQTT transport.
func MQTT(d time.Duration) core.Middleware { return Middleware(d) }

// Redis returns timeout middleware for Redis transport.
func Redis(d time.Duration) core.Middleware { return Middleware(d) }

