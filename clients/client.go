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

// Package clients 提供客户端通用接口和工具
package clients

import (
	"context"
	"time"
)

// Client 通用客户端接口
type Client interface {
	// Init 初始化客户端
	Init() error
	// Close 关闭客户端
	Close() error
	// Ping 健康检查
	Ping(ctx context.Context) error
	// Name 返回客户端名称
	Name() string
}

// PooledClient 支持连接池的客户端接口
type PooledClient interface {
	Client
	// Stats 返回连接池统计信息
	Stats() PoolStats
}

// PoolStats 连接池统计信息
type PoolStats struct {
	ActiveCount  int32         // 活跃连接数
	IdleCount    int32         // 空闲连接数
	TotalCount   int32         // 总连接数
	WaitCount    int64         // 等待获取连接的请求数
	WaitDuration time.Duration // 等待获取连接的总时长
}

// PoolConfig 连接池配置
type PoolConfig struct {
	MaxOpen     int           // 最大打开连接数
	MaxIdle     int           // 最大空闲连接数
	MaxLifetime time.Duration // 连接最大生命周期
	MaxIdleTime time.Duration // 连接最大空闲时间
}

// DefaultPoolConfig 返回默认连接池配置
func DefaultPoolConfig() PoolConfig {
	return PoolConfig{
		MaxOpen:     100,
		MaxIdle:     10,
		MaxLifetime: time.Hour,
		MaxIdleTime: 30 * time.Minute,
	}
}

// RetryConfig 重试配置
type RetryConfig struct {
	MaxRetries  int           // 最大重试次数
	RetryDelay  time.Duration // 重试延迟
	MaxDelay    time.Duration // 最大延迟
	Multiplier  float64       // 延迟乘数
	RetryOnErr  func(error) bool // 判断是否需要重试的函数
}

// DefaultRetryConfig 返回默认重试配置
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries: 3,
		RetryDelay: 100 * time.Millisecond,
		MaxDelay:   10 * time.Second,
		Multiplier: 2.0,
		RetryOnErr: func(err error) bool {
			return err != nil
		},
	}
}

// TimeoutConfig 超时配置
type TimeoutConfig struct {
	ConnectTimeout time.Duration // 连接超时
	ReadTimeout    time.Duration // 读取超时
	WriteTimeout   time.Duration // 写入超时
	DialTimeout    time.Duration // 拨号超时
}

// DefaultTimeoutConfig 返回默认超时配置
func DefaultTimeoutConfig() TimeoutConfig {
	return TimeoutConfig{
		ConnectTimeout: 5 * time.Second,
		ReadTimeout:    30 * time.Second,
		WriteTimeout:   30 * time.Second,
		DialTimeout:    5 * time.Second,
	}
}
