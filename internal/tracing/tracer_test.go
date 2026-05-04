package tracing

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNoopTracer(t *testing.T) {
	tracer := NewNoopTracer()
	ctx := context.Background()

	ctx, span := tracer.Start(ctx, "test-span", Attr("key", "value"))
	assert.NotNil(t, ctx)
	assert.NotNil(t, span)

	span.SetAttribute("test", "value")
	span.SetStatus(StatusOK, "ok")
	span.RecordError(nil)
	span.End()
}

func TestDefaultTracer(t *testing.T) {
	tracer := Default()
	assert.NotNil(t, tracer)

	// Default should be noop
	ctx, span := tracer.Start(context.Background(), "test")
	assert.NotNil(t, ctx)
	span.End()
}

func TestSetDefaultTracer(t *testing.T) {
	original := Default()
	custom := NewNoopTracer()

	SetDefaultTracer(custom)
	assert.Equal(t, custom, Default())

	// nil should not change it
	SetDefaultTracer(nil)
	assert.Equal(t, custom, Default())

	// Restore
	SetDefaultTracer(original)
}

func TestLoadOTelConfig(t *testing.T) {
	// Without env var
	config := LoadOTelConfig()
	assert.False(t, config.Enabled)
	assert.Equal(t, "grpc", config.Protocol)

	// With env var
	os.Setenv("PL_OTEL_ENDPOINT", "localhost:4317")
	defer os.Unsetenv("PL_OTEL_ENDPOINT")

	config = LoadOTelConfig()
	assert.True(t, config.Enabled)
	assert.Equal(t, "localhost:4317", config.Endpoint)
}

func TestSpanConstants(t *testing.T) {
	assert.Equal(t, "pl.resolve", SpanResolve)
	assert.Equal(t, "pl.constraints", SpanConstraints)
	assert.Equal(t, "pl.pipes", SpanPipes)
	assert.Equal(t, "pl.validate", SpanValidate)
}
