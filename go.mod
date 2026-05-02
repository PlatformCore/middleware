module github.com/PlatformCore/middleware

go 1.23.0

require (
	github.com/PlatformCore/engine-core/messaging v0.0.0
	github.com/PlatformCore/engine-core/observability v0.0.0
	github.com/PlatformCore/engine-core/resilience v0.0.0
	github.com/PlatformCore/engine-core/tenant v0.0.0
	github.com/PlatformCore/engine-core/validation v0.0.0
	github.com/PlatformCore/engine-core/security v0.0.0
	github.com/PlatformCore/engine-core/transport v0.0.0
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/google/uuid v1.6.0
	github.com/prometheus/client_golang v1.23.2
	go.opentelemetry.io/otel v1.43.0
	go.opentelemetry.io/otel/trace v1.43.0
	go.opentelemetry.io/otel/metric v1.43.0
	go.uber.org/zap v1.28.0
	golang.org/x/time v0.14.0
	google.golang.org/grpc v1.80.0
)

replace github.com/PlatformCore/engine-core/transport => ../engine-core/transport
replace github.com/PlatformCore/engine-core/observability => ../engine-core/observability
replace github.com/PlatformCore/engine-core/messaging => ../engine-core/messaging
replace github.com/PlatformCore/engine-core/resilience => ../engine-core/resilience

replace github.com/PlatformCore/engine-core/security => ../engine-core/security

replace github.com/PlatformCore/engine-core/validation => ../engine-core/validation

replace github.com/PlatformCore/engine-core/tenant => ../engine-core/tenant


