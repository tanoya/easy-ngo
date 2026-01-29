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

package xprometheus

import (
	"github.com/NetEase-Media/easy-ngo/observability/xmetrics"
	"github.com/prometheus/client_golang/prometheus"
)

// Provider Prometheus指标提供者
type Provider struct {
	config *Config
}

// NewProvider 创建Prometheus指标提供者
func NewProvider(config *Config) xmetrics.Provider {
	return &Provider{
		config: config,
	}
}

// NewCounter 创建新的计数器
func (p *Provider) NewCounter(name string, labelNames ...string) xmetrics.Counter {
	return NewCounterFrom(prometheus.CounterOpts{
		Namespace: p.config.Namespace,
		Subsystem: p.config.Subsystem,
		Name:      name,
		Help:      name,
	}, labelNames)
}

// NewGauge 创建新的仪表盘
func (p *Provider) NewGauge(name string, labelNames ...string) xmetrics.Gauge {
	return NewGaugeFrom(prometheus.GaugeOpts{
		Namespace: p.config.Namespace,
		Subsystem: p.config.Subsystem,
		Name:      name,
		Help:      name,
	}, labelNames)
}

// NewHistogram 创建新的直方图
func (p *Provider) NewHistogram(name string, buckets []float64, labelNames ...string) xmetrics.Histogram {
	return NewHistogramFrom(prometheus.HistogramOpts{
		Namespace: p.config.Namespace,
		Subsystem: p.config.Subsystem,
		Name:      name,
		Help:      name,
		Buckets:   buckets,
	}, labelNames)
}

// NewSummary 创建新的摘要
func (p *Provider) NewSummary(name string, objectives map[float64]float64, labelNames ...string) xmetrics.Summary {
	return NewSummaryFrom(prometheus.SummaryOpts{
		Namespace:  p.config.Namespace,
		Subsystem:  p.config.Subsystem,
		Name:       name,
		Help:       name,
		Objectives: objectives,
	}, labelNames)
}
