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

package xlog

import "sync"

var (
	globalLogger Logger
	loggerMu     sync.RWMutex
)

// WithVendor 设置全局日志实现
func WithVendor(log Logger) {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	globalLogger = log
}

// GetLogger 获取全局日志实例
func GetLogger() Logger {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	return globalLogger
}

// Debugf 格式化输出Debug级别日志
func Debugf(msg string, params ...interface{}) {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	if globalLogger != nil {
		globalLogger.Debugf(msg, params...)
	}
}

// Infof 格式化输出Info级别日志
func Infof(msg string, params ...interface{}) {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	if globalLogger != nil {
		globalLogger.Infof(msg, params...)
	}
}

// Warnf 格式化输出Warn级别日志
func Warnf(msg string, params ...interface{}) {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	if globalLogger != nil {
		globalLogger.Warnf(msg, params...)
	}
}

// Errorf 格式化输出Error级别日志
func Errorf(msg string, params ...interface{}) {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	if globalLogger != nil {
		globalLogger.Errorf(msg, params...)
	}
}

// Fatalf 格式化输出Fatal级别日志并退出程序
func Fatalf(msg string, params ...interface{}) {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	if globalLogger != nil {
		globalLogger.Fatalf(msg, params...)
	}
}

// Panicf 格式化输出Panic级别日志并panic
func Panicf(msg string, params ...interface{}) {
	loggerMu.RLock()
	defer loggerMu.RUnlock()
	if globalLogger != nil {
		globalLogger.Panicf(msg, params...)
	}
}
