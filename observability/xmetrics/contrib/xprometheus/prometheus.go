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

// Package xprometheus 提供基于Prometheus的指标实现
package xprometheus

import (
	"github.com/NetEase-Media/easy-ngo/observability/xmetrics"
	"github.com/prometheus/client_golang/prometheus"
)

// LabelValues 标签值列表
type LabelValues []string

// With 添加标签值
func (lvs LabelValues) With(labelValues ...string) LabelValues {
	if len(labelValues)%2 != 0 {
		labelValues = append(labelValues, "unknown")
	}
	return append(lvs, labelValues...)
}

// Counter Prometheus计数器
type Counter struct {
	cv  *prometheus.CounterVec
	lvs LabelValues
}

// NewCounterFrom 创建并注册新的计数器
func NewCounterFrom(opts prometheus.CounterOpts, labelNames []string) *Counter {
	cv := prometheus.NewCounterVec(opts, labelNames)
	prometheus.MustRegister(cv)
	return NewCounter(cv)
}

// NewCounter 从已有的CounterVec创建计数器
func NewCounter(cv *prometheus.CounterVec) *Counter {
	return &Counter{
		cv: cv,
	}
}

// With 返回带有标签值的计数器
func (c *Counter) With(labelValues ...string) xmetrics.Counter {
	return &Counter{
		cv:  c.cv,
		lvs: c.lvs.With(labelValues...),
	}
}

// Add 增加指定值
func (c *Counter) Add(delta float64) {
	c.cv.With(makeLabels(c.lvs...)).Add(delta)
}

// Inc 增加1
func (c *Counter) Inc() {
	c.cv.With(makeLabels(c.lvs...)).Add(1)
}

// Gauge Prometheus仪表盘
type Gauge struct {
	gv  *prometheus.GaugeVec
	lvs LabelValues
}

// NewGaugeFrom 创建并注册新的仪表盘
func NewGaugeFrom(opts prometheus.GaugeOpts, labelNames []string) *Gauge {
	gv := prometheus.NewGaugeVec(opts, labelNames)
	prometheus.MustRegister(gv)
	return NewGauge(gv)
}

// NewGauge 从已有的GaugeVec创建仪表盘
func NewGauge(gv *prometheus.GaugeVec) *Gauge {
	return &Gauge{
		gv: gv,
	}
}

// With 返回带有标签值的仪表盘
func (g *Gauge) With(labelValues ...string) xmetrics.Gauge {
	return &Gauge{
		gv:  g.gv,
		lvs: g.lvs.With(labelValues...),
	}
}

// Set 设置值
func (g *Gauge) Set(value float64) {
	g.gv.With(makeLabels(g.lvs...)).Set(value)
}

// Add 增加指定值
func (g *Gauge) Add(delta float64) {
	g.gv.With(makeLabels(g.lvs...)).Add(delta)
}

// Sub 减少指定值
func (g *Gauge) Sub(delta float64) {
	g.gv.With(makeLabels(g.lvs...)).Sub(delta)
}

// Inc 增加1
func (g *Gauge) Inc() {
	g.gv.With(makeLabels(g.lvs...)).Add(1)
}

// Dec 减少1
func (g *Gauge) Dec() {
	g.gv.With(makeLabels(g.lvs...)).Sub(1)
}

// Histogram Prometheus直方图
type Histogram struct {
	hv  *prometheus.HistogramVec
	lvs LabelValues
}

// NewHistogramFrom 创建并注册新的直方图
func NewHistogramFrom(opts prometheus.HistogramOpts, labelNames []string) *Histogram {
	hv := prometheus.NewHistogramVec(opts, labelNames)
	prometheus.MustRegister(hv)
	return NewHistogram(hv)
}

// NewHistogram 从已有的HistogramVec创建直方图
func NewHistogram(hv *prometheus.HistogramVec) *Histogram {
	return &Histogram{
		hv: hv,
	}
}

// With 返回带有标签值的直方图
func (h *Histogram) With(labelValues ...string) xmetrics.Histogram {
	return &Histogram{
		hv:  h.hv,
		lvs: h.lvs.With(labelValues...),
	}
}

// Observe 观察一个值
func (h *Histogram) Observe(value float64) {
	h.hv.With(makeLabels(h.lvs...)).Observe(value)
}

// Summary Prometheus摘要
type Summary struct {
	sv  *prometheus.SummaryVec
	lvs LabelValues
}

// NewSummaryFrom 创建并注册新的摘要
func NewSummaryFrom(opts prometheus.SummaryOpts, labelNames []string) *Summary {
	sv := prometheus.NewSummaryVec(opts, labelNames)
	prometheus.MustRegister(sv)
	return NewSummary(sv)
}

// NewSummary 从已有的SummaryVec创建摘要
func NewSummary(sv *prometheus.SummaryVec) *Summary {
	return &Summary{
		sv: sv,
	}
}

// With 返回带有标签值的摘要
func (s *Summary) With(labelValues ...string) xmetrics.Summary {
	return &Summary{
		sv:  s.sv,
		lvs: s.lvs.With(labelValues...),
	}
}

// Observe 观察一个值
func (s *Summary) Observe(value float64) {
	s.sv.With(makeLabels(s.lvs...)).Observe(value)
}

// makeLabels 将标签值列表转换为Prometheus标签映射
func makeLabels(labelValues ...string) prometheus.Labels {
	labels := prometheus.Labels{}
	for i := 0; i < len(labelValues); i += 2 {
		labels[labelValues[i]] = labelValues[i+1]
	}
	return labels
}
