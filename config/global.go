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
	"sync"
	"time"
)

var (
	globalConfig Config
	configMu     sync.RWMutex
)

// WithConfig 设置全局配置实例
func WithConfig(c Config) {
	configMu.Lock()
	defer configMu.Unlock()
	globalConfig = c
}

// GetConfig 获取全局配置实例
func GetConfig() Config {
	configMu.RLock()
	defer configMu.RUnlock()
	return globalConfig
}

// Exists 检查配置键是否存在
func Exists(key string) bool {
	return Get(key) != nil
}

// Get 获取配置值
func Get(key string) interface{} {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return nil
	}
	return globalConfig.Get(key)
}

// GetString 获取字符串配置值
func GetString(key string) string {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return ""
	}
	return globalConfig.GetString(key)
}

// GetInt 获取整数配置值
func GetInt(key string) int {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return 0
	}
	return globalConfig.GetInt(key)
}

// GetInt64 获取64位整数配置值
func GetInt64(key string) int64 {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return 0
	}
	return globalConfig.GetInt64(key)
}

// GetBool 获取布尔配置值
func GetBool(key string) bool {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return false
	}
	return globalConfig.GetBool(key)
}

// GetTime 获取时间配置值
func GetTime(key string) time.Time {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return time.Time{}
	}
	return globalConfig.GetTime(key)
}

// GetDuration 获取时间间隔配置值
func GetDuration(key string) time.Duration {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return 0
	}
	return globalConfig.GetDuration(key)
}

// GetFloat64 获取浮点数配置值
func GetFloat64(key string) float64 {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return 0
	}
	return globalConfig.GetFloat64(key)
}

// GetStringSlice 获取字符串切片配置值
func GetStringSlice(key string) []string {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return nil
	}
	return globalConfig.GetStringSlice(key)
}

// GetStringMap 获取字符串映射配置值
func GetStringMap(key string) map[string]interface{} {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return nil
	}
	return globalConfig.GetStringMap(key)
}

// UnmarshalKey 将指定键的配置反序列化到结构体
func UnmarshalKey(key string, rawVal interface{}) error {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return nil
	}
	return globalConfig.UnmarshalKey(key, rawVal)
}

// Unmarshal 将所有配置反序列化到结构体
func Unmarshal(rawVal interface{}) error {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return nil
	}
	return globalConfig.Unmarshal(rawVal)
}

// IsSet 检查配置键是否存在
func IsSet(key string) bool {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return false
	}
	return globalConfig.IsSet(key)
}

// AllKeys 返回所有配置键
func AllKeys() []string {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return nil
	}
	return globalConfig.AllKeys()
}

// AllSettings 返回所有配置
func AllSettings() map[string]interface{} {
	configMu.RLock()
	defer configMu.RUnlock()
	if globalConfig == nil {
		return nil
	}
	return globalConfig.AllSettings()
}

// MustGet 获取配置值，如果不存在则panic
func MustGet(key string) interface{} {
	val := Get(key)
	if val == nil {
		panic("config key not found: " + key)
	}
	return val
}

// MustGetString 获取字符串配置值，如果不存在则panic
func MustGetString(key string) string {
	if !Exists(key) {
		panic("config key not found: " + key)
	}
	return GetString(key)
}

// GetStringDefault 获取字符串配置值，如果不存在则返回默认值
func GetStringDefault(key string, defaultVal string) string {
	if !Exists(key) {
		return defaultVal
	}
	return GetString(key)
}

// GetIntDefault 获取整数配置值，如果不存在则返回默认值
func GetIntDefault(key string, defaultVal int) int {
	if !Exists(key) {
		return defaultVal
	}
	return GetInt(key)
}

// GetBoolDefault 获取布尔配置值，如果不存在则返回默认值
func GetBoolDefault(key string, defaultVal bool) bool {
	if !Exists(key) {
		return defaultVal
	}
	return GetBool(key)
}

// GetDurationDefault 获取时间间隔配置值，如果不存在则返回默认值
func GetDurationDefault(key string, defaultVal time.Duration) time.Duration {
	if !Exists(key) {
		return defaultVal
	}
	return GetDuration(key)
}
