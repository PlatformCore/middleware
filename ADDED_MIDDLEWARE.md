# Added middleware wrappers

This version adds wrapper middleware for engine packages that are safe and useful in request/response/event pipelines.

## Added wrappers

- `auth` -> wraps `security.TokenManager`
- `jwt` -> wraps `security/jwt.Verifier` or unverified JWT parsing for optional identity extraction
- `permission` -> wraps `security/permission.Enforcer`
- `sanitizer` -> wraps `security/sanitizer`
- `redaction` -> wraps `security/redaction`
- `requestid` -> request id generation/propagation
- `securityheaders` -> response security headers
- `cors` -> CORS response headers
- `validation` -> wraps `validation/schema`
- `audit` -> wraps `observability/audit`
- `tenant` -> wraps `tenant` context propagation
- `hedgedrequest` -> wraps `resilience/hedged_request` (disabled by default, enable only for idempotent handlers)
- `congestioncontrol` -> wraps `resilience/congestion_control`
- `distributedratelimit` -> wraps `resilience/distributed_rate_limit`

## Usage pattern

Each package exposes:

```go
HTTP(opts ...*Options) core.Middleware
GRPC(opts ...*Options) core.Middleware
NATS(opts ...*Options) core.Middleware
Kafka(opts ...*Options) core.Middleware
MQTT(opts ...*Options) core.Middleware
Redis(opts ...*Options) core.Middleware
```

Use them exactly like existing middleware packages such as `metrics.HTTP()` or `tracing.GRPC()`.
