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

package xmetrics

import "sync"

var (
	globalProvider Provider
	providerMu     sync.RWMutex
)

// WithVendor 设置全局指标提供者
func WithVendor(p Provider) {
	providerMu.Lock()
	defer providerMu.Unlock()
	globalProvider = p
}

// GetProvider 获取全局指标提供者
func GetProvider() Provider {
	providerMu.RLock()
	defer providerMu.RUnlock()
	return globalProvider
}

// NewCounter 创建新的计数器
func NewCounter(name string, labelNames ...string) Counter {
	providerMu.RLock()
	defer providerMu.RUnlock()
	if globalProvider == nil {
		return &noopCounter{}
	}
	return globalProvider.NewCounter(name, labelNames...)
}

// NewGauge 创建新的仪表盘
func NewGauge(name string, labelNames ...string) Gauge {
	providerMu.RLock()
	defer providerMu.RUnlock()
	if globalProvider == nil {
		return &noopGauge{}
	}
	return globalProvider.NewGauge(name, labelNames...)
}

// NewHistogram 创建新的直方图
func NewHistogram(name string, buckets []float64, labelNames ...string) Histogram {
	providerMu.RLock()
	defer providerMu.RUnlock()
	if globalProvider == nil {
		return &noopHistogram{}
	}
	return globalProvider.NewHistogram(name, buckets, labelNames...)
}

// NewSummary 创建新的摘要
func NewSummary(name string, objectives map[float64]float64, labelNames ...string) Summary {
	providerMu.RLock()
	defer providerMu.RUnlock()
	if globalProvider == nil {
		return &noopSummary{}
	}
	return globalProvider.NewSummary(name, objectives, labelNames...)
}

// noopCounter 空操作计数器
type noopCounter struct{}

func (n *noopCounter) With(labelValues ...string) Counter { return n }
func (n *noopCounter) Add(delta float64)                  {}
func (n *noopCounter) Inc()                               {}

// noopGauge 空操作仪表盘
type noopGauge struct{}

func (n *noopGauge) With(labelValues ...string) Gauge { return n }
func (n *noopGauge) Set(value float64)                {}
func (n *noopGauge) Add(delta float64)                {}
func (n *noopGauge) Sub(delta float64)                {}
func (n *noopGauge) Inc()                             {}
func (n *noopGauge) Dec()                             {}

// noopHistogram 空操作直方图
type noopHistogram struct{}

func (n *noopHistogram) With(labelValues ...string) Histogram { return n }
func (n *noopHistogram) Observe(value float64)                {}

// noopSummary 空操作摘要
type noopSummary struct{}

func (n *noopSummary) With(labelValues ...string) Summary { return n }
func (n *noopSummary) Observe(value float64)              {}
