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

package xprometheus

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/NetEase-Media/easy-ngo/observability/xmetrics"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Server Prometheus指标服务器
type Server struct {
	config     *Config
	httpServer *http.Server
	mu         sync.Mutex
	running    bool
}

// NewServer 创建Prometheus服务器
func NewServer(config *Config) xmetrics.Server {
	return &Server{
		config: config,
	}
}

// Start 启动指标服务
func (s *Server) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return nil
	}

	mux := http.NewServeMux()
	mux.Handle(s.config.Path, promhttp.Handler())

	s.httpServer = &http.Server{
		Addr:    s.config.Addr,
		Handler: mux,
	}

	s.running = true
	return s.httpServer.ListenAndServe()
}

// Stop 停止指标服务
func (s *Server) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running || s.httpServer == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	s.running = false
	return s.httpServer.Shutdown(ctx)
}

// Address 返回服务地址
func (s *Server) Address() string {
	return fmt.Sprintf("http://%s%s", s.config.Addr, s.config.Path)
}
