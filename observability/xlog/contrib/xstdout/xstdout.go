// Copyright 2023 NetEase Media Technology（Beijing）Co., Ltd.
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

// Package xstdout 提供标准输出的日志实现
// 主要用于应用启动时的Banner输出等场景
package xstdout

import (
	"fmt"
	"os"
	"time"

	"github.com/NetEase-Media/easy-ngo/observability/xlog"
)

// StdoutLogger 标准输出日志实现
type StdoutLogger struct {
	showTimestamp bool
}

// Option 配置选项
type Option func(*StdoutLogger)

// WithTimestamp 启用时间戳输出
func WithTimestamp() Option {
	return func(l *StdoutLogger) {
		l.showTimestamp = true
	}
}

// New 创建新的标准输出日志实例
func New(opts ...Option) *StdoutLogger {
	l := &StdoutLogger{}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

func (s *StdoutLogger) format(level, msg string) string {
	if s.showTimestamp {
		return fmt.Sprintf("%s [%s] %s\n", time.Now().Format(xlog.TIMEFORMAT), level, msg)
	}
	return fmt.Sprintf("[%s] %s\n", level, msg)
}

// Debugf 格式化输出Debug级别日志
func (s *StdoutLogger) Debugf(msg string, params ...interface{}) {
	formatted := fmt.Sprintf(msg, params...)
	fmt.Fprint(os.Stdout, s.format("DEBUG", formatted))
}

// Infof 格式化输出Info级别日志
func (s *StdoutLogger) Infof(msg string, params ...interface{}) {
	formatted := fmt.Sprintf(msg, params...)
	fmt.Fprint(os.Stdout, s.format("INFO", formatted))
}

// Warnf 格式化输出Warn级别日志
func (s *StdoutLogger) Warnf(msg string, params ...interface{}) {
	formatted := fmt.Sprintf(msg, params...)
	fmt.Fprint(os.Stdout, s.format("WARN", formatted))
}

// Errorf 格式化输出Error级别日志
func (s *StdoutLogger) Errorf(msg string, params ...interface{}) {
	formatted := fmt.Sprintf(msg, params...)
	fmt.Fprint(os.Stderr, s.format("ERROR", formatted))
}

// Fatalf 格式化输出Fatal级别日志并退出程序
func (s *StdoutLogger) Fatalf(msg string, params ...interface{}) {
	formatted := fmt.Sprintf(msg, params...)
	fmt.Fprint(os.Stderr, s.format("FATAL", formatted))
	os.Exit(1)
}

// Panicf 格式化输出Panic级别日志并panic
func (s *StdoutLogger) Panicf(msg string, params ...interface{}) {
	formatted := fmt.Sprintf(msg, params...)
	output := s.format("PANIC", formatted)
	fmt.Fprint(os.Stderr, output)
	panic(formatted)
}
