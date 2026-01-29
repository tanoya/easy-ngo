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

// Package xgin 提供Gin服务器的应用插件
package xgin

import (
	"context"
	"sync"

	"github.com/NetEase-Media/easy-ngo/application/hooks"
	"github.com/NetEase-Media/easy-ngo/config"
	"github.com/NetEase-Media/easy-ngo/observability/xlog"
	"github.com/NetEase-Media/easy-ngo/server/contrib/xgin"
	"github.com/gin-gonic/gin"
)

// ConfigKey 配置键
const ConfigKey = "server"

var (
	server     *xgin.Server
	serverOnce sync.Once
)

func init() {
	hooks.RegisterInitialize(initialize)
	hooks.RegisterStarting(start)
	hooks.RegisterStopping(stop)
}

// initialize 初始化阶段
func initialize(ctx context.Context) error {
	var err error
	serverOnce.Do(func() {
		cfg := xgin.DefaultConfig()
		if configErr := config.UnmarshalKey(ConfigKey, cfg); configErr != nil {
			xlog.Warnf("failed to load server config: %v, using defaults", configErr)
		}

		if validateErr := cfg.Validate(); validateErr != nil {
			err = validateErr
			return
		}

		server = xgin.New(cfg)
		err = server.Init()
	})
	return err
}

// start 启动阶段
func start(ctx context.Context) error {
	if server == nil {
		return nil
	}
	return server.Serve()
}

// stop 停止阶段
func stop(ctx context.Context) error {
	if server == nil {
		return nil
	}
	return server.ShutdownWithContext(ctx)
}

// Server 返回服务器实例
func Server() *xgin.Server {
	return server
}

// Engine 返回Gin引擎
func Engine() *gin.Engine {
	if server == nil {
		return nil
	}
	return server.Engine
}

// GET 注册GET路由
func GET(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.GET(relativePath, handler)
	}
}

// POST 注册POST路由
func POST(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.POST(relativePath, handler)
	}
}

// PUT 注册PUT路由
func PUT(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.PUT(relativePath, handler)
	}
}

// DELETE 注册DELETE路由
func DELETE(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.DELETE(relativePath, handler)
	}
}

// PATCH 注册PATCH路由
func PATCH(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.PATCH(relativePath, handler)
	}
}

// HEAD 注册HEAD路由
func HEAD(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.HEAD(relativePath, handler)
	}
}

// OPTIONS 注册OPTIONS路由
func OPTIONS(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.OPTIONS(relativePath, handler)
	}
}

// Any 注册所有HTTP方法的路由
func Any(relativePath string, handler gin.HandlerFunc) {
	if server != nil {
		server.Any(relativePath, handler)
	}
}

// Group 创建路由组
func Group(relativePath string, handlers ...gin.HandlerFunc) *gin.RouterGroup {
	if server != nil {
		return server.Group(relativePath, handlers...)
	}
	return nil
}

// Use 使用中间件
func Use(middleware ...gin.HandlerFunc) {
	if server != nil {
		server.Use(middleware...)
	}
}
