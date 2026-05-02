package circuitbreaker

import "github.com/PlatformCore/engine-core/transport/core"

func HTTP(opts Options) core.Middleware  { return Middleware(opts) }
func GRPC(opts Options) core.Middleware  { return Middleware(opts) }
func NATS(opts Options) core.Middleware  { return Middleware(opts) }
func Kafka(opts Options) core.Middleware { return Middleware(opts) }
func MQTT(opts Options) core.Middleware  { return Middleware(opts) }
func Redis(opts Options) core.Middleware { return Middleware(opts) }

