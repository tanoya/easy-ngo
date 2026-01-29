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

package config

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// ViperConfig 基于Viper的配置实现
type ViperConfig struct {
	viper    *viper.Viper
	watchers map[string][]func(key string, value interface{})
	mu       sync.RWMutex
}

// New 创建新的配置实例
func New() Config {
	return &ViperConfig{
		viper:    viper.New(),
		watchers: make(map[string][]func(key string, value interface{})),
	}
}

// NewWithOptions 使用选项创建配置实例
func NewWithOptions(opts ...ViperOption) Config {
	v := &ViperConfig{
		viper:    viper.New(),
		watchers: make(map[string][]func(key string, value interface{})),
	}
	for _, opt := range opts {
		opt(v)
	}
	return v
}

// ViperOption 配置选项函数类型
type ViperOption func(*ViperConfig)

// WithEnvPrefix 设置环境变量前缀
func WithEnvPrefix(prefix string) ViperOption {
	return func(v *ViperConfig) {
		v.viper.SetEnvPrefix(prefix)
		v.viper.AutomaticEnv()
	}
}

// WithConfigFile 设置配置文件
func WithConfigFile(path string) ViperOption {
	return func(v *ViperConfig) {
		v.viper.SetConfigFile(path)
	}
}

// Init 初始化配置
func (vc *ViperConfig) Init(protocols ...string) error {
	for _, protocol := range protocols {
		idx := strings.Index(protocol, "://")
		if idx == -1 {
			// 假设是文件路径
			if err := vc.initFromFile(protocol); err != nil {
				return err
			}
			continue
		}

		scheme := protocol[:idx]
		path := protocol[idx+3:]

		switch Source(scheme) {
		case SourceEnv:
			vc.initEnv(path)
		case SourceFile:
			if err := vc.initFile(path); err != nil {
				return err
			}
		default:
			return fmt.Errorf("unsupported config source: %s", scheme)
		}
	}
	return nil
}

// initFromFile 直接从文件路径初始化
func (vc *ViperConfig) initFromFile(path string) error {
	vc.viper.SetConfigFile(path)
	return vc.viper.ReadInConfig()
}

// initEnv 初始化环境变量配置
func (vc *ViperConfig) initEnv(protocol string) {
	kvs := strings.Split(protocol, ";")
	for _, kv := range kvs {
		if strings.HasPrefix(kv, "prefix=") {
			vc.viper.SetEnvPrefix(strings.TrimPrefix(kv, "prefix="))
		}
	}
	vc.viper.AutomaticEnv()
	vc.viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
}

// initFile 初始化文件配置
func (vc *ViperConfig) initFile(protocol string) error {
	kvs := strings.Split(protocol, ";")
	for _, kv := range kvs {
		switch {
		case strings.HasPrefix(kv, "name="):
			vc.viper.SetConfigName(strings.TrimPrefix(kv, "name="))
		case strings.HasPrefix(kv, "type="):
			vc.viper.SetConfigType(strings.TrimPrefix(kv, "type="))
		case strings.HasPrefix(kv, "path="):
			paths := strings.Split(strings.TrimPrefix(kv, "path="), ",")
			for _, path := range paths {
				vc.viper.AddConfigPath(path)
			}
		}
	}
	return vc.viper.ReadInConfig()
}

// Get 获取配置值
func (vc *ViperConfig) Get(key string) interface{} {
	return vc.viper.Get(key)
}

// GetString 获取字符串配置值
func (vc *ViperConfig) GetString(key string) string {
	return vc.viper.GetString(key)
}

// GetInt 获取整数配置值
func (vc *ViperConfig) GetInt(key string) int {
	return vc.viper.GetInt(key)
}

// GetInt64 获取64位整数配置值
func (vc *ViperConfig) GetInt64(key string) int64 {
	return vc.viper.GetInt64(key)
}

// GetBool 获取布尔配置值
func (vc *ViperConfig) GetBool(key string) bool {
	return vc.viper.GetBool(key)
}

// GetTime 获取时间配置值
func (vc *ViperConfig) GetTime(key string) time.Time {
	return vc.viper.GetTime(key)
}

// GetDuration 获取时间间隔配置值
func (vc *ViperConfig) GetDuration(key string) time.Duration {
	return vc.viper.GetDuration(key)
}

// GetFloat64 获取浮点数配置值
func (vc *ViperConfig) GetFloat64(key string) float64 {
	return vc.viper.GetFloat64(key)
}

// GetStringSlice 获取字符串切片配置值
func (vc *ViperConfig) GetStringSlice(key string) []string {
	return vc.viper.GetStringSlice(key)
}

// GetStringMap 获取字符串映射配置值
func (vc *ViperConfig) GetStringMap(key string) map[string]interface{} {
	return vc.viper.GetStringMap(key)
}

// UnmarshalKey 将指定键的配置反序列化到结构体
func (vc *ViperConfig) UnmarshalKey(key string, rawVal interface{}) error {
	return vc.viper.UnmarshalKey(key, rawVal)
}

// Unmarshal 将所有配置反序列化到结构体
func (vc *ViperConfig) Unmarshal(rawVal interface{}) error {
	return vc.viper.Unmarshal(rawVal)
}

// IsSet 检查配置键是否存在
func (vc *ViperConfig) IsSet(key string) bool {
	return vc.viper.IsSet(key)
}

// AllKeys 返回所有配置键
func (vc *ViperConfig) AllKeys() []string {
	return vc.viper.AllKeys()
}

// AllSettings 返回所有配置
func (vc *ViperConfig) AllSettings() map[string]interface{} {
	return vc.viper.AllSettings()
}

// Watch 监听配置变化
func (vc *ViperConfig) Watch(key string, callback func(key string, value interface{})) {
	vc.mu.Lock()
	defer vc.mu.Unlock()

	vc.watchers[key] = append(vc.watchers[key], callback)

	// 只在第一次注册时启用文件监听
	if len(vc.watchers) == 1 {
		vc.viper.WatchConfig()
		vc.viper.OnConfigChange(func(e fsnotify.Event) {
			vc.notifyWatchers()
		})
	}
}

// StopWatch 停止监听
func (vc *ViperConfig) StopWatch(key string) {
	vc.mu.Lock()
	defer vc.mu.Unlock()
	delete(vc.watchers, key)
}

// notifyWatchers 通知所有监听者
func (vc *ViperConfig) notifyWatchers() {
	vc.mu.RLock()
	defer vc.mu.RUnlock()

	for key, callbacks := range vc.watchers {
		value := vc.Get(key)
		for _, callback := range callbacks {
			go callback(key, value)
		}
	}
}

// ConfigFile 返回使用的配置文件路径
func (vc *ViperConfig) ConfigFile() string {
	return vc.viper.ConfigFileUsed()
}

// ConfigType 返回配置文件类型
func (vc *ViperConfig) ConfigType() string {
	configFile := vc.viper.ConfigFileUsed()
	if configFile == "" {
		return ""
	}
	ext := filepath.Ext(configFile)
	if len(ext) > 1 {
		return ext[1:]
	}
	return ""
}
