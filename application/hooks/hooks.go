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

// Package hooks 提供应用生命周期钩子管理
package hooks

import (
	"context"
	"sync"
)

// Phase 生命周期阶段
type Phase string

const (
	PhaseInitialize Phase = "Initialize" // 初始化阶段
	PhaseStarting   Phase = "Starting"   // 启动阶段
	PhaseRunning    Phase = "Running"    // 运行阶段
	PhaseStopping   Phase = "Stopping"   // 停止阶段
)

// HookFunc 钩子函数类型
type HookFunc func(ctx context.Context) error

var (
	globalHooks = make(map[Phase][]HookFunc)
	mu          sync.RWMutex
)

// Register 注册钩子函数到指定阶段
func Register(phase Phase, fns ...HookFunc) {
	mu.Lock()
	defer mu.Unlock()
	globalHooks[phase] = append(globalHooks[phase], fns...)
}

// RegisterInitialize 注册初始化阶段钩子
func RegisterInitialize(fns ...HookFunc) {
	Register(PhaseInitialize, fns...)
}

// RegisterStarting 注册启动阶段钩子
func RegisterStarting(fns ...HookFunc) {
	Register(PhaseStarting, fns...)
}

// RegisterStopping 注册停止阶段钩子
func RegisterStopping(fns ...HookFunc) {
	Register(PhaseStopping, fns...)
}

// GetHooks 获取指定阶段的所有钩子函数
func GetHooks(phase Phase) []HookFunc {
	mu.RLock()
	defer mu.RUnlock()
	return globalHooks[phase]
}

// Clear 清除指定阶段的所有钩子（主要用于测试）
func Clear(phase Phase) {
	mu.Lock()
	defer mu.Unlock()
	delete(globalHooks, phase)
}

// ClearAll 清除所有钩子（主要用于测试）
func ClearAll() {
	mu.Lock()
	defer mu.Unlock()
	globalHooks = make(map[Phase][]HookFunc)
}
