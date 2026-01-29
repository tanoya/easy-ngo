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

// Package signals 提供系统信号处理功能
package signals

import (
	"os"
	"os/signal"
	"syscall"
)

// ShutdownFunc 关闭回调函数类型
// grace 参数指示是否为优雅关闭（true）还是强制关闭（false）
type ShutdownFunc func(grace bool)

// Shutdown 注册系统关闭信号处理
// 当接收到关闭信号时，会调用 stop 回调函数
// 如果收到第二个信号，程序会强制退出
func Shutdown(stop ShutdownFunc) {
	sig := make(chan os.Signal, 2)
	signal.Notify(sig, shutdownSignals...)

	go func() {
		s := <-sig
		// 优雅关闭：SIGQUIT 为非优雅关闭，其他信号为优雅关闭
		go stop(s != syscall.SIGQUIT)
		// 如果再次收到信号，强制退出
		<-sig
		os.Exit(128 + int(s.(syscall.Signal)))
	}()
}

// StopNotify 创建一个channel用于接收关闭信号
func StopNotify() <-chan os.Signal {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, shutdownSignals...)
	return sig
}
