package tracing

import (
	"os"
)

// OTelConfig holds OpenTelemetry configuration.
type OTelConfig struct {
	Endpoint string `json:"endpoint"`
	Protocol string `json:"protocol"` // "grpc" or "http"
	Enabled  bool   `json:"enabled"`
}

// LoadOTelConfig reads OTel configuration from environment variables.
func LoadOTelConfig() OTelConfig {
	endpoint := os.Getenv("PL_OTEL_ENDPOINT")
	protocol := os.Getenv("PL_OTEL_PROTOCOL")
	if protocol == "" {
		protocol = "grpc"
	}

	return OTelConfig{
		Endpoint: endpoint,
		Protocol: protocol,
		Enabled:  endpoint != "",
	}
}
