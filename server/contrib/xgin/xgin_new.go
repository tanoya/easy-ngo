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

// Package xgin 提供基于Gin的HTTP服务器实现
package xgin

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/NetEase-Media/easy-ngo/observability/xlog"
	"github.com/NetEase-Media/easy-ngo/observability/xmetrics"
	"github.com/NetEase-Media/easy-ngo/server"
	"github.com/gin-gonic/gin"
)

// Server Gin HTTP服务器
type Server struct {
	*gin.Engine
	httpServer *http.Server
	config     *Config
	listener   net.Listener
	metrics    *server.HTTPMetrics
}

// New 创建新的Gin服务器
func New(config *Config) *Server {
	s := &Server{
		config: config,
		Engine: gin.New(),
	}

	if config.EnabledMetrics {
		s.metrics = server.NewHTTPMetrics(xmetrics.GetProvider(), config.Metrics.Bucket)
	}

	return s
}

// NewWithEngine 使用已有的Gin引擎创建服务器
func NewWithEngine(config *Config, engine *gin.Engine) *Server {
	s := &Server{
		config: config,
		Engine: engine,
	}

	if config.EnabledMetrics {
		s.metrics = server.NewHTTPMetrics(xmetrics.GetProvider(), config.Metrics.Bucket)
	}

	return s
}

// Init 初始化服务器
func (s *Server) Init() error {
	// 设置运行模式
	gin.SetMode(string(s.config.Mode))

	// 添加恢复中间件
	s.Use(gin.Recovery())

	// 添加指标中间件
	if s.config.EnabledMetrics && s.metrics != nil {
		s.metrics.Init()
		s.Use(s.metricsMiddleware())
	}

	// 添加链路追踪中间件
	if s.config.EnabledTracer {
		s.Use(s.traceMiddleware())
	}

	// 创建监听器
	listener, err := net.Listen("tcp", s.Address())
	if err != nil {
		xlog.Errorf("gin Init error: %s", err)
		return err
	}
	s.listener = listener

	xlog.Infof("gin server initialized, listening on %s", s.Address())
	return nil
}

// Serve 启动服务
func (s *Server) Serve() error {
	s.httpServer = &http.Server{
		Addr:              s.Address(),
		Handler:           s,
		ReadTimeout:       s.config.ReadTimeout,
		WriteTimeout:      s.config.WriteTimeout,
		ReadHeaderTimeout: s.config.ReadHeaderTimeout,
		IdleTimeout:       s.config.IdleTimeout,
		MaxHeaderBytes:    s.config.MaxHeaderBytes,
	}

	xlog.Infof("gin server starting on %s", s.Address())
	err := s.httpServer.Serve(s.listener)
	if err != nil && err != http.ErrServerClosed {
		xlog.Errorf("gin server error: %s", err)
		return err
	}
	return nil
}

// Shutdown 优雅关闭服务
func (s *Server) Shutdown() error {
	return s.ShutdownWithContext(context.Background())
}

// ShutdownWithContext 带上下文的优雅关闭
func (s *Server) ShutdownWithContext(ctx context.Context) error {
	if s.httpServer == nil {
		return nil
	}

	xlog.Infof("gin server shutting down...")
	if err := s.httpServer.Shutdown(ctx); err != nil {
		xlog.Errorf("gin server shutdown error: %s", err)
		return err
	}
	xlog.Infof("gin server stopped")
	return nil
}

// Healthz 健康检查
func (s *Server) Healthz() bool {
	return true
}

// Address 返回服务地址
func (s *Server) Address() string {
	return fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
}

// Router 返回路由器
func (s *Server) Router() server.Router {
	return &ginRouter{engine: s.Engine}
}

// metricsMiddleware 指标中间件
func (s *Server) metricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		s.metrics.Record(server.HTTPLabels{
			URL:    c.Request.URL.Path,
			Method: c.Request.Method,
			Code:   c.Writer.Status(),
			Domain: c.Request.Host,
		}, start, time.Now())
	}
}

// ginRouter Gin路由器适配器
type ginRouter struct {
	engine       *gin.Engine
	routerGroup  *gin.RouterGroup
}

func (r *ginRouter) GET(relativePath string, handler interface{}) {
	r.handle(http.MethodGet, relativePath, handler)
}

func (r *ginRouter) POST(relativePath string, handler interface{}) {
	r.handle(http.MethodPost, relativePath, handler)
}

func (r *ginRouter) PUT(relativePath string, handler interface{}) {
	r.handle(http.MethodPut, relativePath, handler)
}

func (r *ginRouter) DELETE(relativePath string, handler interface{}) {
	r.handle(http.MethodDelete, relativePath, handler)
}

func (r *ginRouter) PATCH(relativePath string, handler interface{}) {
	r.handle(http.MethodPatch, relativePath, handler)
}

func (r *ginRouter) HEAD(relativePath string, handler interface{}) {
	r.handle(http.MethodHead, relativePath, handler)
}

func (r *ginRouter) OPTIONS(relativePath string, handler interface{}) {
	r.handle(http.MethodOptions, relativePath, handler)
}

func (r *ginRouter) Any(relativePath string, handler interface{}) {
	if h, ok := handler.(gin.HandlerFunc); ok {
		if r.routerGroup != nil {
			r.routerGroup.Any(relativePath, h)
		} else {
			r.engine.Any(relativePath, h)
		}
	}
}

func (r *ginRouter) Handle(method server.Method, relativePath string, handler interface{}) {
	r.handle(string(method), relativePath, handler)
}

func (r *ginRouter) Group(relativePath string) server.Router {
	var group *gin.RouterGroup
	if r.routerGroup != nil {
		group = r.routerGroup.Group(relativePath)
	} else {
		group = r.engine.Group(relativePath)
	}
	return &ginRouter{engine: r.engine, routerGroup: group}
}

func (r *ginRouter) handle(method, relativePath string, handler interface{}) {
	if h, ok := handler.(gin.HandlerFunc); ok {
		if r.routerGroup != nil {
			r.routerGroup.Handle(method, relativePath, h)
		} else {
			r.engine.Handle(method, relativePath, h)
		}
	}
}
