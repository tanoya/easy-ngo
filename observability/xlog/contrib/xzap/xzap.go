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

// Package xzap 提供基于Zap的日志实现
package xzap

import (
	"io"
	"os"
	"path"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/NetEase-Media/easy-ngo/observability/xlog"
)

// ZapLogger 基于Zap的日志实现
type ZapLogger struct {
	level     *zap.AtomicLevel
	logger    *zap.Logger
	sugared   *zap.SugaredLogger
}

// New 创建新的ZapLogger实例
func New(config *Config) (xlog.Logger, error) {
	// 默认只记录info以上的日志
	level := zap.NewAtomicLevelAt(zapcore.InfoLevel)
	if err := level.UnmarshalText([]byte(config.Level)); err != nil {
		return nil, err
	}

	encoderCfg := zapcore.EncoderConfig{
		TimeKey:        config.TimeKey,
		LevelKey:       config.LevelKey,
		NameKey:        config.NameKey,
		CallerKey:      config.CallerKey,
		FunctionKey:    config.FunctionKey,
		MessageKey:     config.MessageKey,
		StacktraceKey:  config.StacktraceKey,
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalColorLevelEncoder,
		EncodeTime:     zapcore.TimeEncoderOfLayout(xlog.TIMEFORMAT),
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	if !config.Console {
		encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	}

	var encoder zapcore.Encoder
	switch config.Format {
	case FormatJSON:
		encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	default:
		encoder = zapcore.NewConsoleEncoder(encoderCfg)
	}

	var core zapcore.Core
	if config.Console {
		core = zapcore.NewCore(encoder, os.Stdout, level)
	} else {
		rlog, err := newRotateLog(config, config.Path, config.Suffix)
		if err != nil {
			return nil, err
		}
		relog, err := newRotateLog(config, config.ErrorPath, config.ErrorSuffix)
		if err != nil {
			return nil, err
		}
		elv := zapcore.ErrorLevel
		if errlogLevel, err := zapcore.ParseLevel(string(config.ErrlogLevel)); err == nil {
			elv = errlogLevel
		}
		core = zapcore.NewTee(
			zapcore.NewCore(encoder, zapcore.AddSync(rlog), level),
			zapcore.NewCore(encoder, zapcore.AddSync(relog), elv),
		)
	}

	zapOption := make([]zap.Option, 0)
	if config.WritableCaller {
		zapOption = append(zapOption, zap.AddCaller(), zap.AddCallerSkip(config.AddCallerSkip))
	}
	if config.WritableStack {
		zapOption = append(zapOption, zap.AddStacktrace(zapcore.ErrorLevel))
	}

	logger := zap.New(core, zapOption...)
	return &ZapLogger{
		level:   &level,
		logger:  logger,
		sugared: logger.Sugar(),
	}, nil
}

// newRotateLog 创建日志轮转写入器
func newRotateLog(config *Config, p, suffix string) (io.Writer, error) {
	dir, err := filepath.Abs(p)
	if err != nil {
		return nil, err
	}
	linkName := path.Join(dir, config.FileName+"."+suffix)
	return &lumberjack.Logger{
		Filename:   linkName,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		LocalTime:  true,
		Compress:   config.Compress,
	}, nil
}

// Debug 输出Debug级别日志
func (z *ZapLogger) Debug(msg string, fields ...zap.Field) {
	z.logger.Debug(msg, fields...)
}

// Info 输出Info级别日志
func (z *ZapLogger) Info(msg string, fields ...zap.Field) {
	z.logger.Info(msg, fields...)
}

// Warn 输出Warn级别日志
func (z *ZapLogger) Warn(msg string, fields ...zap.Field) {
	z.logger.Warn(msg, fields...)
}

// Error 输出Error级别日志
func (z *ZapLogger) Error(msg string, fields ...zap.Field) {
	z.logger.Error(msg, fields...)
}

// SugaredLogger 返回底层的SugaredLogger
func (z *ZapLogger) SugaredLogger() *zap.SugaredLogger {
	return z.sugared
}

// Logger 返回底层的Logger
func (z *ZapLogger) Logger() *zap.Logger {
	return z.logger
}

// Debugf 格式化输出Debug级别日志
func (z *ZapLogger) Debugf(msg string, params ...interface{}) {
	z.sugared.Debugf(msg, params...)
}

// Infof 格式化输出Info级别日志
func (z *ZapLogger) Infof(msg string, params ...interface{}) {
	z.sugared.Infof(msg, params...)
}

// Warnf 格式化输出Warn级别日志
func (z *ZapLogger) Warnf(msg string, params ...interface{}) {
	z.sugared.Warnf(msg, params...)
}

// Errorf 格式化输出Error级别日志
func (z *ZapLogger) Errorf(msg string, params ...interface{}) {
	z.sugared.Errorf(msg, params...)
}

// Fatalf 格式化输出Fatal级别日志并退出程序
func (z *ZapLogger) Fatalf(msg string, params ...interface{}) {
	z.sugared.Fatalf(msg, params...)
}

// Panicf 格式化输出Panic级别日志并panic
func (z *ZapLogger) Panicf(msg string, params ...interface{}) {
	z.sugared.Panicf(msg, params...)
}

// SetLevel 设置日志级别
func (z *ZapLogger) SetLevel(level xlog.Level) {
	_ = z.level.UnmarshalText([]byte(level))
}

// GetLevel 获取当前日志级别
func (z *ZapLogger) GetLevel() xlog.Level {
	return xlog.Level(z.level.String())
}

// Sync 同步日志缓冲
func (z *ZapLogger) Sync() error {
	return z.logger.Sync()
}
