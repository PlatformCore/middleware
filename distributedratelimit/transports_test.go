package distributedratelimit

import "testing"

func TestTransportsReturnMiddleware(t *testing.T) {
	if HTTP() == nil || GRPC() == nil || NATS() == nil || Kafka() == nil || MQTT() == nil || Redis() == nil {
		t.Fatal("nil middleware")
	}
}
