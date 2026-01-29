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
	"time"

	"github.com/NetEase-Media/easy-ngo/observability/xmetrics"
)

// Mode 运行模式
type Mode string

// 运行模式常量
const (
	ModeDebug   Mode = "debug"
	ModeRelease Mode = "release"
	ModeTest    Mode = "test"
)

// MetricsConfig 指标配置
type MetricsConfig struct {
	Bucket xmetrics.Bucket // 直方图桶配置
}

// Config 服务器配置
type Config struct {
	Host              string        // 监听主机
	Port              int           // 监听端口
	Mode              Mode          // 运行模式
	EnabledMetrics    bool          // 是否启用指标
	EnabledTracer     bool          // 是否启用链路追踪
	Metrics           MetricsConfig // 指标配置
	ReadTimeout       time.Duration // 读取超时
	WriteTimeout      time.Duration // 写入超时
	ReadHeaderTimeout time.Duration // 读取请求头超时
	IdleTimeout       time.Duration // 空闲连接超时
	MaxHeaderBytes    int           // 最大请求头大小
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Host:              "",
		Port:              8080,
		Mode:              ModeRelease,
		EnabledMetrics:    false,
		EnabledTracer:     false,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MB
		Metrics: MetricsConfig{
			Bucket: xmetrics.Bucket{
				Start:  1,
				Factor: 2,
				Count:  15,
			},
		},
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.Port <= 0 || c.Port > 65535 {
		c.Port = 8080
	}
	return nil
}
