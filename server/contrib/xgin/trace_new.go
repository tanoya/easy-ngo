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

package xgin

import (
	"strings"

	"github.com/NetEase-Media/easy-ngo/observability/xtracer"
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/propagation"
	semconv "go.opentelemetry.io/otel/semconv/v1.14.0"
)

var tracer xtracer.Tracer

// traceMiddleware 链路追踪中间件
func (s *Server) traceMiddleware() gin.HandlerFunc {
	tracer = xtracer.GetTracer("gin")

	return func(c *gin.Context) {
		// 跳过健康检查路径
		if strings.HasPrefix(c.Request.RequestURI, "/health") {
			c.Next()
			return
		}

		// 从请求头提取上下文
		propagator := xtracer.GetTextMapPropagator()
		ctx := propagator.Extract(c.Request.Context(), propagation.HeaderCarrier(c.Request.Header))

		// 创建新的Span
		spanName := c.FullPath()
		if spanName == "" {
			spanName = c.Request.URL.Path
		}

		ctx, span := tracer.Start(ctx, spanName, xtracer.WithSpanKind(xtracer.SpanKindServer))
		defer span.End()

		// 设置请求属性
		span.SetAttributes(
			semconv.HTTPURLKey.String(c.Request.URL.String()),
			semconv.HTTPMethodKey.String(c.Request.Method),
			semconv.HTTPTargetKey.String(c.Request.URL.Path),
			semconv.HTTPHostKey.String(c.Request.Host),
			semconv.HTTPSchemeKey.String(c.Request.URL.Scheme),
			semconv.HTTPRequestContentLengthKey.Int64(c.Request.ContentLength),
			semconv.NetHostNameKey.String(c.Request.Host),
		)

		// 用户代理
		if ua := c.Request.UserAgent(); ua != "" {
			span.SetAttributes(semconv.HTTPUserAgentKey.String(ua))
		}

		// 客户端IP
		if clientIP := c.ClientIP(); clientIP != "" {
			span.SetAttributes(semconv.HTTPClientIPKey.String(clientIP))
		}

		// 替换请求上下文
		c.Request = c.Request.WithContext(ctx)

		// 执行下一个处理器
		c.Next()

		// 记录响应状态
		statusCode := c.Writer.Status()
		span.SetAttributes(semconv.HTTPStatusCodeKey.Int(statusCode))

		// 根据状态码设置Span状态
		if statusCode >= 400 {
			span.SetAttributes(semconv.HTTPStatusCodeKey.Int(statusCode))
		}
	}
}
