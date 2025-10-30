package observability

import (
	"context"
	"fmt"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/shdennlin/golang-basic-project-structure/internal/infrastructure/config"
)

// TracingProvider manages the OpenTelemetry tracer provider
type TracingProvider struct {
	provider *sdktrace.TracerProvider
	config   config.TracingConfig
}

// NewTracingProvider creates and configures a new tracing provider
func NewTracingProvider(ctx context.Context, cfg config.TracingConfig, serviceName string) (*TracingProvider, error) {
	if !cfg.Enabled {
		// Return a no-op provider if tracing is disabled
		return &TracingProvider{
			provider: sdktrace.NewTracerProvider(),
			config:   cfg,
		}, nil
	}

	// Create resource with service information
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion("1.0.0"), // Could be made configurable
		),
		resource.WithHost(),        // Add host information
		resource.WithOS(),          // Add OS information
		resource.WithProcess(),     // Add process information
		resource.WithContainer(),   // Add container information (if running in container)
		resource.WithFromEnv(),     // Add information from OTEL_RESOURCE_ATTRIBUTES env var
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource: %w", err)
	}

	// Create exporter based on configuration
	var exporter sdktrace.SpanExporter
	switch cfg.ExporterType {
	case "stdout":
		exporter, err = createStdoutExporter()
	case "jaeger":
		return nil, fmt.Errorf("jaeger exporter not yet implemented - add go.opentelemetry.io/otel/exporters/jaeger")
	case "zipkin":
		return nil, fmt.Errorf("zipkin exporter not yet implemented - add go.opentelemetry.io/otel/exporters/zipkin")
	case "otlp":
		return nil, fmt.Errorf("otlp exporter not yet implemented - add go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc")
	default:
		return nil, fmt.Errorf("unknown exporter type: %s", cfg.ExporterType)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create %s exporter: %w", cfg.ExporterType, err)
	}

	// Configure sampler based on sample rate
	var sampler sdktrace.Sampler
	if cfg.SampleRate >= 1.0 {
		// Always sample
		sampler = sdktrace.AlwaysSample()
	} else if cfg.SampleRate <= 0.0 {
		// Never sample
		sampler = sdktrace.NeverSample()
	} else {
		// Probabilistic sampling
		sampler = sdktrace.TraceIDRatioBased(cfg.SampleRate)
	}

	// Create tracer provider with exporter, sampler, and resource
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter), // Batch spans for efficiency
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler),
	)

	// Set as global tracer provider
	otel.SetTracerProvider(provider)

	return &TracingProvider{
		provider: provider,
		config:   cfg,
	}, nil
}

// createStdoutExporter creates a stdout trace exporter for development
func createStdoutExporter() (sdktrace.SpanExporter, error) {
	// Pretty print to stdout
	return stdouttrace.New(
		stdouttrace.WithWriter(os.Stdout),
		stdouttrace.WithPrettyPrint(),
	)
}

// Shutdown shuts down the tracer provider gracefully
func (tp *TracingProvider) Shutdown(ctx context.Context) error {
	if tp.provider == nil {
		return nil
	}
	return tp.provider.Shutdown(ctx)
}

// Tracer returns a named tracer
func (tp *TracingProvider) Tracer(name string) trace.Tracer {
	return tp.provider.Tracer(name)
}

// ForceFlush forces all pending spans to be exported
func (tp *TracingProvider) ForceFlush(ctx context.Context) error {
	if tp.provider == nil {
		return nil
	}
	return tp.provider.ForceFlush(ctx)
}

// IsEnabled returns whether tracing is enabled
func (tp *TracingProvider) IsEnabled() bool {
	return tp.config.Enabled
}

// GetSampleRate returns the configured sample rate
func (tp *TracingProvider) GetSampleRate() float64 {
	return tp.config.SampleRate
}
