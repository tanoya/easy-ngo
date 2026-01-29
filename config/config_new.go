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

// Package config 提供统一的配置管理功能
package config

import (
	"time"
)

// Source 配置源类型
type Source string

const (
	SourceEnv    Source = "env"    // 环境变量
	SourceFile   Source = "file"   // 配置文件
	SourceEtcd   Source = "etcd"   // Etcd配置中心
	SourceConsul Source = "consul" // Consul配置中心
	SourceHTTP   Source = "http"   // HTTP远程配置
)

// Config 配置接口
// 提供配置值的读取和反序列化功能
type Config interface {
	// Get 获取任意类型的配置值
	Get(key string) interface{}

	// GetString 获取字符串配置值
	GetString(key string) string

	// GetInt 获取整数配置值
	GetInt(key string) int

	// GetInt64 获取64位整数配置值
	GetInt64(key string) int64

	// GetBool 获取布尔配置值
	GetBool(key string) bool

	// GetTime 获取时间配置值
	GetTime(key string) time.Time

	// GetDuration 获取时间间隔配置值
	GetDuration(key string) time.Duration

	// GetFloat64 获取浮点数配置值
	GetFloat64(key string) float64

	// GetStringSlice 获取字符串切片配置值
	GetStringSlice(key string) []string

	// GetStringMap 获取字符串映射配置值
	GetStringMap(key string) map[string]interface{}

	// UnmarshalKey 将指定键的配置反序列化到结构体
	UnmarshalKey(key string, rawVal interface{}) error

	// Unmarshal 将所有配置反序列化到结构体
	Unmarshal(rawVal interface{}) error

	// Init 初始化配置
	Init(protocols ...string) error

	// IsSet 检查配置键是否存在
	IsSet(key string) bool

	// AllKeys 返回所有配置键
	AllKeys() []string

	// AllSettings 返回所有配置
	AllSettings() map[string]interface{}
}

// WatchableConfig 可监听变化的配置接口
type WatchableConfig interface {
	Config

	// Watch 监听配置变化
	Watch(key string, callback func(key string, value interface{}))

	// StopWatch 停止监听
	StopWatch(key string)
}

// ValidatableConfig 可验证的配置接口
type ValidatableConfig interface {
	Config

	// Validate 验证配置
	Validate() error

	// ValidateKey 验证指定键的配置
	ValidateKey(key string) error
}
