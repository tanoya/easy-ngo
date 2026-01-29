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

// Package server 提供HTTP服务器抽象
package server

import (
	"context"
	"net/http"
)

// Method HTTP方法类型
type Method string

// HTTP方法常量
const (
	MethodGet     Method = http.MethodGet
	MethodHead    Method = http.MethodHead
	MethodPost    Method = http.MethodPost
	MethodPut     Method = http.MethodPut
	MethodPatch   Method = http.MethodPatch
	MethodDelete  Method = http.MethodDelete
	MethodConnect Method = http.MethodConnect
	MethodOptions Method = http.MethodOptions
	MethodTrace   Method = http.MethodTrace
)

// Server HTTP服务器接口
type Server interface {
	// Init 初始化服务器
	Init() error

	// Serve 启动服务
	Serve() error

	// Shutdown 优雅关闭服务
	Shutdown() error

	// ShutdownWithContext 带上下文的优雅关闭
	ShutdownWithContext(ctx context.Context) error

	// Healthz 健康检查
	Healthz() bool

	// Address 返回服务地址
	Address() string

	// Router 返回路由器
	Router() Router
}

// Router 路由接口
type Router interface {
	// GET 注册GET请求处理器
	GET(relativePath string, handler interface{})
	// POST 注册POST请求处理器
	POST(relativePath string, handler interface{})
	// PUT 注册PUT请求处理器
	PUT(relativePath string, handler interface{})
	// DELETE 注册DELETE请求处理器
	DELETE(relativePath string, handler interface{})
	// PATCH 注册PATCH请求处理器
	PATCH(relativePath string, handler interface{})
	// HEAD 注册HEAD请求处理器
	HEAD(relativePath string, handler interface{})
	// OPTIONS 注册OPTIONS请求处理器
	OPTIONS(relativePath string, handler interface{})
	// Any 注册所有HTTP方法的处理器
	Any(relativePath string, handler interface{})
	// Handle 注册指定方法的处理器
	Handle(method Method, relativePath string, handler interface{})
	// Group 创建路由组
	Group(relativePath string) Router
}

// Middleware 中间件函数类型
type Middleware func(next http.Handler) http.Handler

// HandlerFunc HTTP处理函数类型
type HandlerFunc func(ctx Context)

// Context HTTP请求上下文接口
type Context interface {
	// Request 返回原始HTTP请求
	Request() *http.Request

	// Writer 返回响应写入器
	Writer() http.ResponseWriter

	// Context 返回Go上下文
	Context() context.Context

	// Param 获取路径参数
	Param(key string) string

	// Query 获取查询参数
	Query(key string) string

	// GetHeader 获取请求头
	GetHeader(key string) string

	// SetHeader 设置响应头
	SetHeader(key, value string)

	// Status 设置响应状态码
	Status(code int)

	// JSON 返回JSON响应
	JSON(code int, obj interface{})

	// String 返回字符串响应
	String(code int, format string, values ...interface{})

	// Data 返回二进制数据响应
	Data(code int, contentType string, data []byte)

	// Redirect 重定向
	Redirect(code int, location string)

	// Bind 绑定请求数据到结构体
	Bind(obj interface{}) error

	// BindJSON 绑定JSON请求数据
	BindJSON(obj interface{}) error

	// BindQuery 绑定查询参数
	BindQuery(obj interface{}) error

	// Set 设置上下文值
	Set(key string, value interface{})

	// Get 获取上下文值
	Get(key string) (interface{}, bool)

	// Next 执行下一个处理器
	Next()

	// Abort 中止请求处理
	Abort()

	// AbortWithStatus 中止并设置状态码
	AbortWithStatus(code int)

	// AbortWithStatusJSON 中止并返回JSON
	AbortWithStatusJSON(code int, obj interface{})
}
