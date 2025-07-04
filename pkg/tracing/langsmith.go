package tracing

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	// LangSmith API endpoint for OpenTelemetry traces
	DefaultLangSmithEndpoint = "api.smith.langchain.com"
	
	// Service name for gcursor in LangSmith
	ServiceName = "gcursor"
	
	// Default project name for LangSmith
	DefaultProjectName = "gcursor-traces"
	
	// OTLP traces endpoint path
	OTLPTracesPath = "/otel/v1/traces"
)

// LangSmithTracer wraps OpenTelemetry tracing for LangSmith integration
type LangSmithTracer struct {
	tracer   trace.Tracer
	provider *sdktrace.TracerProvider
	enabled  bool
}

// Config holds LangSmith tracing configuration
type Config struct {
	APIKey      string
	ProjectName string
	Endpoint    string
	ServiceName string
	Enabled     bool
}

// loadEnvFile attempts to load environment variables from .env files
func loadEnvFile() {
	// Try to find .env file in current directory or parent directories
	envPaths := []string{
		".env",
		".env.local", 
		filepath.Join("..", ".env"),
		filepath.Join("..", ".env.local"),
	}
	
	// Also try to load from the executable's directory
	if execPath, err := os.Executable(); err == nil {
		execDir := filepath.Dir(execPath)
		envPaths = append(envPaths, 
			filepath.Join(execDir, ".env"),
			filepath.Join(execDir, ".env.local"),
		)
	}
	
	// Try to load the first .env file found
	for _, envPath := range envPaths {
		if _, err := os.Stat(envPath); err == nil {
			if err := godotenv.Load(envPath); err == nil {
				// Successfully loaded .env file - don't print anything to avoid noise
				break
			}
		}
	}
}

// GetConfigFromEnv loads LangSmith configuration from environment variables and .env files
func GetConfigFromEnv() *Config {
	// Automatically load .env file if it exists
	loadEnvFile()
	
	config := &Config{
		APIKey:      os.Getenv("LANGSMITH_API_KEY"),
		ProjectName: getEnvOrDefault("LANGSMITH_PROJECT", DefaultProjectName),
		Endpoint:    getEnvOrDefault("LANGSMITH_ENDPOINT", DefaultLangSmithEndpoint),
		ServiceName: getEnvOrDefault("LANGSMITH_SERVICE_NAME", ServiceName),
		Enabled:     os.Getenv("LANGSMITH_TRACING") == "true",
	}
	
	// Enable tracing if API key is provided and not explicitly disabled
	if config.APIKey != "" && os.Getenv("LANGSMITH_TRACING") != "false" {
		config.Enabled = true
	}
	
	return config
}

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// NewLangSmithTracer creates a new LangSmith tracer with the given configuration
func NewLangSmithTracer(config *Config) (*LangSmithTracer, error) {
	if !config.Enabled || config.APIKey == "" {
		return &LangSmithTracer{enabled: false}, nil
	}
	
	// Create OTLP HTTP exporter for LangSmith
	headers := map[string]string{
		"x-api-key": config.APIKey,
	}
	
	// Add project name to headers if specified
	if config.ProjectName != "" {
		headers["LANGSMITH_PROJECT"] = config.ProjectName
	}
	
	exporter, err := otlptracehttp.New(
		context.Background(),
		otlptracehttp.WithEndpoint(config.Endpoint),
		otlptracehttp.WithURLPath(OTLPTracesPath),
		otlptracehttp.WithHeaders(headers),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP exporter: %w", err)
	}
	
	// Create resource with service information
	res := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(config.ServiceName),
		semconv.ServiceVersion("1.0.0"),
		attribute.String("langsmith.project", config.ProjectName),
	)
	
	// Create trace provider
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter,
			sdktrace.WithBatchTimeout(5*time.Second),
			sdktrace.WithMaxExportBatchSize(100),
		),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
	)
	
	// Set global trace provider
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	
	// Create tracer
	tracer := provider.Tracer(config.ServiceName)
	
	return &LangSmithTracer{
		tracer:   tracer,
		provider: provider,
		enabled:  true,
	}, nil
}

// IsEnabled returns whether tracing is enabled
func (t *LangSmithTracer) IsEnabled() bool {
	return t.enabled
}

// StartSpan starts a new tracing span
func (t *LangSmithTracer) StartSpan(ctx context.Context, name string, attributes ...attribute.KeyValue) (context.Context, trace.Span) {
	if !t.enabled {
		return ctx, trace.SpanFromContext(ctx)
	}
	
	return t.tracer.Start(ctx, name, trace.WithAttributes(attributes...))
}

// StartLLMSpan starts a span specifically for LLM calls
func (t *LangSmithTracer) StartLLMSpan(ctx context.Context, model, provider string, attributes ...attribute.KeyValue) (context.Context, trace.Span) {
	if !t.enabled {
		return ctx, trace.SpanFromContext(ctx)
	}
	
	attrs := []attribute.KeyValue{
		attribute.String("llm.vendor", provider),
		attribute.String("llm.request.model", model),
		attribute.String("llm.request.type", "chat"),
	}
	attrs = append(attrs, attributes...)
	
	return t.tracer.Start(ctx, "llm", trace.WithAttributes(attrs...))
}

// StartToolSpan starts a span for tool execution
func (t *LangSmithTracer) StartToolSpan(ctx context.Context, toolName string, attributes ...attribute.KeyValue) (context.Context, trace.Span) {
	if !t.enabled {
		return ctx, trace.SpanFromContext(ctx)
	}
	
	attrs := []attribute.KeyValue{
		attribute.String("tool.name", toolName),
	}
	attrs = append(attrs, attributes...)
	
	return t.tracer.Start(ctx, "tool", trace.WithAttributes(attrs...))
}

// AddLLMAttributes adds common LLM attributes to a span
func (t *LangSmithTracer) AddLLMAttributes(span trace.Span, inputTokens, outputTokens int, temperature float64) {
	if !t.enabled {
		return
	}
	
	span.SetAttributes(
		attribute.Int("llm.usage.input_tokens", inputTokens),
		attribute.Int("llm.usage.output_tokens", outputTokens),
		attribute.Int("llm.usage.total_tokens", inputTokens+outputTokens),
		attribute.Float64("llm.request.temperature", temperature),
	)
}

// AddToolAttributes adds tool-specific attributes to a span
func (t *LangSmithTracer) AddToolAttributes(span trace.Span, toolName string, success bool, errorMsg string) {
	if !t.enabled {
		return
	}
	
	attrs := []attribute.KeyValue{
		attribute.String("tool.name", toolName),
		attribute.Bool("tool.success", success),
	}
	
	if errorMsg != "" {
		attrs = append(attrs, attribute.String("tool.error", errorMsg))
	}
	
	span.SetAttributes(attrs...)
}

// RecordEvent records an event on the span
func (t *LangSmithTracer) RecordEvent(span trace.Span, name string, attributes ...attribute.KeyValue) {
	if !t.enabled {
		return
	}
	
	span.AddEvent(name, trace.WithAttributes(attributes...))
}

// Shutdown gracefully shuts down the tracer
func (t *LangSmithTracer) Shutdown(ctx context.Context) error {
	if !t.enabled || t.provider == nil {
		return nil
	}
	
	return t.provider.Shutdown(ctx)
}

// Global tracer instance
var globalTracer *LangSmithTracer

// InitGlobalTracer initializes the global LangSmith tracer
func InitGlobalTracer() error {
	config := GetConfigFromEnv()
	tracer, err := NewLangSmithTracer(config)
	if err != nil {
		return fmt.Errorf("failed to initialize LangSmith tracer: %w", err)
	}
	
	globalTracer = tracer
	return nil
}

// GetGlobalTracer returns the global tracer instance
func GetGlobalTracer() *LangSmithTracer {
	if globalTracer == nil {
		// Return a disabled tracer if not initialized
		return &LangSmithTracer{enabled: false}
	}
	return globalTracer
}

// ShutdownGlobalTracer shuts down the global tracer
func ShutdownGlobalTracer(ctx context.Context) error {
	if globalTracer != nil {
		return globalTracer.Shutdown(ctx)
	}
	return nil
}