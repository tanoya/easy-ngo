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

// Package xmetrics 提供统一的指标接口
package xmetrics

// Counter 计数器接口
// 用于单调递增的指标，如请求总数
type Counter interface {
	// With 返回带有标签值的计数器
	With(labelValues ...string) Counter
	// Add 增加指定值
	Add(delta float64)
	// Inc 增加1
	Inc()
}

// Gauge 仪表盘接口
// 用于可增可减的指标，如当前连接数
type Gauge interface {
	// With 返回带有标签值的仪表盘
	With(labelValues ...string) Gauge
	// Set 设置值
	Set(value float64)
	// Add 增加指定值
	Add(delta float64)
	// Sub 减少指定值
	Sub(delta float64)
	// Inc 增加1
	Inc()
	// Dec 减少1
	Dec()
}

// Histogram 直方图接口
// 用于观察值的分布，如请求延迟
type Histogram interface {
	// With 返回带有标签值的直方图
	With(labelValues ...string) Histogram
	// Observe 观察一个值
	Observe(value float64)
}

// Summary 摘要接口
// 用于计算分位数
type Summary interface {
	// With 返回带有标签值的摘要
	With(labelValues ...string) Summary
	// Observe 观察一个值
	Observe(value float64)
}

// Provider 指标提供者接口
type Provider interface {
	// NewCounter 创建新的计数器
	NewCounter(name string, labelNames ...string) Counter
	// NewGauge 创建新的仪表盘
	NewGauge(name string, labelNames ...string) Gauge
	// NewHistogram 创建新的直方图
	NewHistogram(name string, buckets []float64, labelNames ...string) Histogram
	// NewSummary 创建新的摘要
	NewSummary(name string, objectives map[float64]float64, labelNames ...string) Summary
}

// Server 指标服务器接口
type Server interface {
	// Start 启动指标服务
	Start() error
	// Stop 停止指标服务
	Stop() error
	// Address 返回服务地址
	Address() string
}

// Bucket 直方图桶配置
type Bucket struct {
	Start  float64 // 起始值
	Factor float64 // 增长因子
	Count  int     // 桶数量
}

// DefaultBuckets 默认的直方图桶边界
var DefaultBuckets = []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}

// LinearBuckets 创建线性增长的桶边界
func LinearBuckets(start, width float64, count int) []float64 {
	buckets := make([]float64, count)
	for i := range buckets {
		buckets[i] = start + float64(i)*width
	}
	return buckets
}

// ExponentialBuckets 创建指数增长的桶边界
func ExponentialBuckets(start, factor float64, count int) []float64 {
	buckets := make([]float64, count)
	for i := range buckets {
		buckets[i] = start
		start *= factor
	}
	return buckets
}
