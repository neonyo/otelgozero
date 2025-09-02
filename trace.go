package otelgozero

import (
	"context"
	"github.com/go-logr/logr"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding/gzip"
	"log"
	"net/http"
	"os"
	"time"
)

// 设置应用资源
func newResource(ctx context.Context, serviceName string) *resource.Resource {
	hostName, _ := os.Hostname()
	r, err := resource.New(
		ctx,
		resource.WithFromEnv(),
		resource.WithProcess(), // runtime信息 process.runtime.name: go/gc, process.runtime.version: go1.20.1s
		resource.WithTelemetrySDK(),
		resource.WithHost(),
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName), // 应用名
			//semconv.ServiceVersionKey.String(os.Getenv("SERVICE_VERSION")), // 应用版本
			semconv.DeploymentEnvironmentName(os.Getenv("ENV_SERVER")), // 部署环境
			semconv.HostNameKey.String(hostName),                       // 主机名
		),
	)

	if err != nil {
		log.Fatalf("%s: %v", "Failed to create OpenTelemetry resource", err)
	}
	return r
}

func newGrpcExporterAndSpanProcessor(ctx context.Context, endpoint, token string) (*otlptrace.Exporter, sdktrace.SpanProcessor) {
	headers := map[string]string{"Authentication": token}
	traceExporter, err := otlptrace.New(
		ctx,
		otlptracegrpc.NewClient(
			otlptracegrpc.WithInsecure(),
			otlptracegrpc.WithEndpoint(endpoint),
			otlptracegrpc.WithHeaders(headers),
			otlptracegrpc.WithDialOption(grpc.WithBlock()),
			otlptracegrpc.WithCompressor(gzip.Name),
		),
	)
	if err != nil {
		log.Fatalf("%s: %v", "Failed to create the OpenTelemetry trace exporter", err)
	}
	batchSpanProcessor := sdktrace.NewBatchSpanProcessor(traceExporter)
	return traceExporter, batchSpanProcessor
}

func InitTraceProvider(name, endpoint, token string) (func(), *sdktrace.TracerProvider) {
	ctx := context.Background()

	var traceExporter *otlptrace.Exporter
	var batchSpanProcessor sdktrace.SpanProcessor
	traceExporter, batchSpanProcessor = newGrpcExporterAndSpanProcessor(ctx, endpoint, token)
	otelResource := newResource(ctx, name)

	traceProvider := sdktrace.NewTracerProvider(
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithResource(otelResource),
		sdktrace.WithSpanProcessor(batchSpanProcessor))
	logger := logr.New(&customLogger{})
	otel.SetLogger(logger)
	otel.SetTracerProvider(traceProvider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))

	return func() {
		cxt, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if err := traceExporter.Shutdown(cxt); err != nil {
			otel.Handle(err)
		}
	}, traceProvider
}

// NewHttpTrace 根据header生存新的trace
func NewHttpTrace(tp *sdktrace.TracerProvider, r *http.Request, name string) (context.Context, trace.Span) {
	spanCtx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	if name == "" {
		name = r.URL.Path
	}
	return tp.Tracer("otel-go-tracer").Start(spanCtx, r.URL.Path)
}

// NewTrace 根据context生成新的trace
func NewTrace(ctx context.Context, name string) (ok bool, spanCtx context.Context, span trace.Span) {
	var c context.Context
	if c, ok = ctx.Value("spanCtx").(context.Context); ok {
		tracer := otel.Tracer("otel-go-tracer")
		spanCtx, span = tracer.Start(c, name)
	}
	return
}
