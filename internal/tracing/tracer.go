// Package tracing provides an abstraction layer for composition tracing.
// The default build uses a noop tracer. With the "otel" build tag, actual
// OpenTelemetry instrumentation is used (requires OTel SDK dependencies).
package tracing

import (
	"context"
)

// SpanKind identifies the type of span.
type SpanKind int

const (
	SpanKindInternal SpanKind = iota
	SpanKindServer
)

// Span represents an active trace span.
type Span interface {
	End()
	SetAttribute(key string, value interface{})
	SetStatus(code StatusCode, description string)
	RecordError(err error)
}

// StatusCode represents the status of a span.
type StatusCode int

const (
	StatusOK    StatusCode = 0
	StatusError StatusCode = 1
)

// Tracer creates spans for composition validation stages.
type Tracer interface {
	Start(ctx context.Context, name string, attrs ...Attribute) (context.Context, Span)
}

// Attribute is a key-value pair attached to a span.
type Attribute struct {
	Key   string
	Value interface{}
}

// Attr creates an attribute.
func Attr(key string, value interface{}) Attribute {
	return Attribute{Key: key, Value: value}
}

// noopSpan is a no-op span implementation.
type noopSpan struct{}

func (s *noopSpan) End()                                       {}
func (s *noopSpan) SetAttribute(key string, value interface{}) {}
func (s *noopSpan) SetStatus(code StatusCode, desc string)     {}
func (s *noopSpan) RecordError(err error)                      {}

// noopTracer is a no-op tracer implementation.
type noopTracer struct{}

func (t *noopTracer) Start(ctx context.Context, name string, attrs ...Attribute) (context.Context, Span) {
	return ctx, &noopSpan{}
}

// NewNoopTracer returns a tracer that does nothing.
func NewNoopTracer() Tracer {
	return &noopTracer{}
}

// Default tracer used when OTel is not enabled.
var defaultTracer Tracer = NewNoopTracer()

// SetDefaultTracer sets the global default tracer.
func SetDefaultTracer(t Tracer) {
	if t != nil {
		defaultTracer = t
	}
}

// Default returns the current default tracer.
func Default() Tracer {
	return defaultTracer
}

// ValidationStages defines standard span names for validation pipeline stages.
const (
	SpanResolve     = "pl.resolve"
	SpanConstraints = "pl.constraints"
	SpanPipes       = "pl.pipes"
	SpanSchema      = "pl.schema"
	SpanDeprecation = "pl.deprecation"
	SpanValidate    = "pl.validate"
)
