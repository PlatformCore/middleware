package testkit

import "github.com/PlatformCore/engine-core/transport/core"

func FakeContext() *core.Context { return core.New(nil, core.TransportHTTP, "test") }

