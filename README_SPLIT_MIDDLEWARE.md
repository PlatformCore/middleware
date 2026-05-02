# libpack v11 Middleware Wrapper SDK

This ZIP contains the wrapper/middleware layer only. It is designed to sit on top of the Engine/Core SDK.

It wraps only packages that make sense in a request/response/event pipeline, such as:

- logging
- metrics
- tracing
- recovery
- timeout
- retry
- ratelimit
- idempotency
- propagation
- policy
- loadshedding
- bulkhead
- circuitbreaker
- adaptive concurrency
- backpressure

Usage example:

```go
import (
    mwmetrics "github.com/PlatformCore/middleware/metrics"
    mwtrace "github.com/PlatformCore/middleware/tracing"
    "github.com/PlatformCore/engine-core/transport/core"
)

chain := core.Compose(
    mwtrace.HTTP(),
    mwmetrics.HTTP(),
)
```

For local development, extract this ZIP beside `libpack-v11-engine-core-sdk`; the `replace` paths in `go.mod` already point to that sibling folder.

