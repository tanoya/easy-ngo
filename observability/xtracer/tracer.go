// Copyright 2022 NetEase Media Technology（Beijing）Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// 	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package xtracer 提供基于OpenTelemetry的链路追踪功能
package xtracer

import (
	"context"
	"io"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/jaeger"
	otlp "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.14.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Tracer 是 trace.Tracer 的别名
type Tracer = trace.Tracer

// Provider 链路追踪提供者接口
type Provider interface {
	trace.TracerProvider
	ForceFlush(ctx context.Context) error
	Shutdown(ctx context.Context) error
}

// Span 类型和常量的快捷访问
const (
	FlagsSampled        = trace.FlagsSampled
	SpanKindUnspecified = trace.SpanKindUnspecified
	SpanKindInternal    = trace.SpanKindInternal
	SpanKindServer      = trace.SpanKindServer
	SpanKindClient      = trace.SpanKindClient
	SpanKindProducer    = trace.SpanKindProducer
	SpanKindConsumer    = trace.SpanKindConsumer
)

// 类型别名
type (
	Span        = trace.Span
	SpanContext = trace.SpanContext
)

// 函数快捷访问
var (
	ContextWithRemoteSpanContext = trace.ContextWithRemoteSpanContext
	ContextWithSpan              = trace.ContextWithSpan
	ContextWithSpanContext       = trace.ContextWithSpanContext
	LinkFromContext              = trace.LinkFromContext
	WithSpanKind                 = trace.WithSpanKind
	WithAttributes               = trace.WithAttributes
	SpanFromContext              = trace.SpanFromContext
	SpanContextFromContext       = trace.SpanContextFromContext
)

// OTEL 类型别名
type (
	ErrorHandler     = otel.ErrorHandler
	ErrorHandlerFunc = otel.ErrorHandlerFunc
)

// OTEL 函数快捷访问
var (
	GetTracer            = otel.Tracer
	GetTracerProvider    = otel.GetTracerProvider
	SetTracerProvider    = otel.SetTracerProvider
	GetTextMapPropagator = otel.GetTextMapPropagator
	SetTextMapPropagator = otel.SetTextMapPropagator
	Handle               = otel.Handle
	GetErrorHandler      = otel.GetErrorHandler
	SetErrorHandler      = otel.SetErrorHandler
	SetLogger            = otel.SetLogger
	OtelVersion          = otel.Version
)

// New 根据配置创建新的链路追踪提供者
func New(config *Config) Provider {
	var exp sdktrace.SpanExporter
	switch config.ExporterName {
	case ExporterNameJaeger:
		exp = newJaegerExporter(config.ExporterEndpoint)
	case ExporterNameOTLP:
		exp = newOtlpExporter(config.ExporterEndpoint)
	default:
		exp = NewStdoutExporter()
	}
	return NewProvider(config, exp)
}

// NewProvider 创建链路追踪提供者
func NewProvider(config *Config, exp sdktrace.SpanExporter) Provider {
	res := resource.NewSchemaless(
		semconv.TelemetrySDKLanguageGo,
		semconv.ServiceNameKey.String(config.ServiceName),
	)

	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.TraceIDRatioBased(config.SampleRate))),
		sdktrace.WithResource(res),
	)

	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	return provider
}

// WithVendor 设置全局链路追踪提供者
func WithVendor(provider Provider) {
	otel.SetTracerProvider(provider)
}

// WithTextMapPropagator 设置全局的文本映射传播器
func WithTextMapPropagator(propagator propagation.TextMapPropagator) {
	otel.SetTextMapPropagator(propagator)
}

// NewFileExporter 创建文件导出器
func NewFileExporter(w io.Writer) sdktrace.SpanExporter {
	if w == nil {
		w = os.Stdout
	}
	exp, err := stdouttrace.New(
		stdouttrace.WithPrettyPrint(),
		stdouttrace.WithWriter(w),
	)
	if err != nil {
		panic("failed to initialize file trace exporter: " + err.Error())
	}
	return exp
}

// NewStdoutExporter 创建标准输出导出器
func NewStdoutExporter() sdktrace.SpanExporter {
	exp, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
	if err != nil {
		panic("failed to initialize stdout trace exporter: " + err.Error())
	}
	return exp
}

// newJaegerExporter 创建Jaeger导出器
func newJaegerExporter(url string) sdktrace.SpanExporter {
	exp, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(url)))
	if err != nil {
		panic("failed to initialize jaeger trace exporter: " + err.Error())
	}
	return exp
}

// newOtlpExporter 创建OTLP导出器
func newOtlpExporter(url string) sdktrace.SpanExporter {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(ctx, url,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		panic("failed to connect to otlp trace exporter: " + err.Error())
	}

	exp, err := otlp.New(ctx, otlp.WithGRPCConn(conn))
	if err != nil {
		panic("failed to initialize otlp trace exporter: " + err.Error())
	}
	return exp
}

// StartSpan 启动新的Span
func StartSpan(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, Span) {
	return GetTracer("easy-ngo").Start(ctx, name, opts...)
}

// StartSpanFromContext 从上下文启动新的Span
func StartSpanFromContext(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, Span) {
	return StartSpan(ctx, name, opts...)
}
