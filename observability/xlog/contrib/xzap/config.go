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

package xzap

// Format 日志格式类型
type Format string

// Level 日志级别类型
type Level string

// 日志格式常量
const (
	FormatJSON Format = "json"
	FormatText Format = "text"
)

// 日志级别常量
const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
	LevelPanic Level = "panic"
	LevelFatal Level = "fatal"
)

// Config 日志配置
type Config struct {
	Format         Format // 日志格式，支持json、text
	Level          Level  // 要记录的日志级别
	Path           string // 保存日志文件的路径
	ErrorPath      string // 错误日志文件路径
	FileName       string // 日志文件名
	MaxAge         int    // 保留旧文件的最大天数
	MaxBackups     int    // 保留旧文件的最大个数
	MaxSize        int    // 日志文件的最大大小（MB）
	Compress       bool   // 是否压缩旧文件
	Pattern        string // 日志格式的正则表达式
	Console        bool   // 是否输出到控制台
	Suffix         string // 日志文件后缀
	ErrorSuffix    string // 错误日志文件后缀
	ErrlogLevel    Level  // 错误日志级别
	WritableCaller bool   // 是否输出调用者信息
	WritableStack  bool   // 是否输出堆栈信息
	AddCallerSkip  int    // 跳过堆栈信息层数
	TimeKey        string // 时间字段键名
	LevelKey       string // 级别字段键名
	NameKey        string // 名称字段键名
	CallerKey      string // 调用者字段键名
	FunctionKey    string // 函数字段键名
	MessageKey     string // 消息字段键名
	StacktraceKey  string // 堆栈字段键名
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Format:         FormatJSON,
		Level:          LevelInfo,
		Path:           "./logs",
		ErrorPath:      "./logs",
		FileName:       "app",
		MaxAge:         7,
		MaxBackups:     7,
		MaxSize:        1024,
		Compress:       false,
		Console:        false,
		Suffix:         "log",
		ErrorSuffix:    "error.log",
		ErrlogLevel:    LevelError,
		WritableCaller: true,
		WritableStack:  false,
		AddCallerSkip:  1,
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "file",
		FunctionKey:    "func",
		MessageKey:     "msg",
		StacktraceKey:  "stack",
	}
}

// Validate 验证配置
func (c *Config) Validate() error {
	// TODO: 添加配置验证逻辑
	return nil
}
