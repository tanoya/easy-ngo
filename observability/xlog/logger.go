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

// Package xlog 提供统一的日志接口
package xlog

import "context"

// TIMEFORMAT 默认时间格式
const TIMEFORMAT = "2006-01-02 15:04:05.999"

// Level 日志级别
type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
	LevelPanic Level = "panic"
	LevelFatal Level = "fatal"
)

// Format 日志格式
type Format string

const (
	FormatJSON Format = "json"
	FormatText Format = "text"
)

// Field 日志字段
type Field struct {
	Key   string
	Value interface{}
}

// Logger 日志接口
type Logger interface {
	// Debugf 格式化输出Debug级别日志
	Debugf(msg string, params ...interface{})
	// Infof 格式化输出Info级别日志
	Infof(msg string, params ...interface{})
	// Warnf 格式化输出Warn级别日志
	Warnf(msg string, params ...interface{})
	// Errorf 格式化输出Error级别日志
	Errorf(msg string, params ...interface{})
	// Fatalf 格式化输出Fatal级别日志并退出程序
	Fatalf(msg string, params ...interface{})
	// Panicf 格式化输出Panic级别日志并panic
	Panicf(msg string, params ...interface{})
}

// ExtendedLogger 扩展日志接口
type ExtendedLogger interface {
	Logger

	// Debug 输出Debug级别日志
	Debug(msg string, fields ...Field)
	// Info 输出Info级别日志
	Info(msg string, fields ...Field)
	// Warn 输出Warn级别日志
	Warn(msg string, fields ...Field)
	// Error 输出Error级别日志
	Error(msg string, fields ...Field)
	// Fatal 输出Fatal级别日志并退出程序
	Fatal(msg string, fields ...Field)
	// Panic 输出Panic级别日志并panic
	Panic(msg string, fields ...Field)

	// WithContext 返回带有上下文的日志器
	WithContext(ctx context.Context) Logger
	// WithFields 返回带有预设字段的日志器
	WithFields(fields ...Field) Logger
	// WithName 返回带有名称的日志器
	WithName(name string) Logger
}

// LevelLogger 支持动态日志级别的接口
type LevelLogger interface {
	Logger

	// SetLevel 设置日志级别
	SetLevel(level Level)
	// GetLevel 获取当前日志级别
	GetLevel() Level
}
