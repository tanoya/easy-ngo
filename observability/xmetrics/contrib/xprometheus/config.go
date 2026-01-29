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

// Config Prometheus配置
type Config struct {
	Namespace string // 指标命名空间
	Subsystem string // 指标子系统
	Path      string // 指标暴露路径
	Addr      string // 监听地址
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Namespace: "",
		Subsystem: "",
		Path:      "/metrics",
		Addr:      ":8888",
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	// TODO: 添加配置验证逻辑
	return nil
}
