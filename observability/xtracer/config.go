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

package xtracer

// ExporterName 导出器名称类型
type ExporterName string

// 导出器名称常量
const (
	ExporterNameJaeger ExporterName = "jaeger" // Jaeger导出器
	ExporterNameOTLP   ExporterName = "otlp"   // OTLP导出器
	ExporterNameStdout ExporterName = "stdout" // 标准输出导出器
)

// Config 链路追踪配置
type Config struct {
	SampleRate       float64      // 采样率 (0.0-1.0)
	ExporterName     ExporterName // 导出器名称
	ExporterEndpoint string       // 导出器端点地址
	ServiceName      string       // 服务名称
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		SampleRate:   1.0,
		ExporterName: ExporterNameStdout,
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	// TODO: 添加配置验证逻辑
	return nil
}
