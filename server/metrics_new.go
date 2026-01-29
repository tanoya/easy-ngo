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

package server

import (
	"strconv"
	"time"

	"github.com/NetEase-Media/easy-ngo/observability/xmetrics"
)

// 指标名称常量
const (
	MetricRequestTotal    = "http_request_total"
	MetricRequestDuration = "http_request_duration_ms"
	MetricRequestSize     = "http_request_size_bytes"
	MetricResponseSize    = "http_response_size_bytes"
)

// 标签名称常量
const (
	LabelDomain = "domain"
	LabelURL    = "url"
	LabelMethod = "method"
	LabelCode   = "code"
)

// HTTPMetrics HTTP指标收集器
type HTTPMetrics struct {
	provider        xmetrics.Provider
	bucket          xmetrics.Bucket
	requestTotal    xmetrics.Counter
	requestDuration xmetrics.Histogram
	requestSize     xmetrics.Histogram
	responseSize    xmetrics.Histogram
}

// HTTPLabels HTTP请求标签
type HTTPLabels struct {
	URL    string
	Method string
	Code   int
	Domain string
}

// NewHTTPMetrics 创建新的HTTP指标收集器
func NewHTTPMetrics(provider xmetrics.Provider, bucket xmetrics.Bucket) *HTTPMetrics {
	return &HTTPMetrics{
		provider: provider,
		bucket:   bucket,
	}
}

// Init 初始化指标
func (m *HTTPMetrics) Init() {
	if m.provider == nil {
		return
	}

	labels := []string{LabelDomain, LabelURL, LabelMethod, LabelCode}
	buckets := m.exponentialBuckets(m.bucket.Start, m.bucket.Factor, m.bucket.Count)

	m.requestTotal = m.provider.NewCounter(MetricRequestTotal, labels...)
	m.requestDuration = m.provider.NewHistogram(MetricRequestDuration, buckets, labels...)
	m.requestSize = m.provider.NewHistogram(MetricRequestSize, xmetrics.DefaultBuckets, labels...)
	m.responseSize = m.provider.NewHistogram(MetricResponseSize, xmetrics.DefaultBuckets, labels...)
}

// Record 记录HTTP请求指标
func (m *HTTPMetrics) Record(labels HTTPLabels, start, end time.Time) {
	if m.requestTotal == nil || m.requestDuration == nil {
		return
	}

	code := strconv.Itoa(labels.Code)
	m.requestTotal.With(LabelDomain, labels.Domain, LabelURL, labels.URL, LabelMethod, labels.Method, LabelCode, code).Inc()

	duration := float64(end.Sub(start).Milliseconds())
	m.requestDuration.With(LabelDomain, labels.Domain, LabelURL, labels.URL, LabelMethod, labels.Method, LabelCode, code).Observe(duration)
}

// RecordWithSize 记录HTTP请求指标（包含请求和响应大小）
func (m *HTTPMetrics) RecordWithSize(labels HTTPLabels, start, end time.Time, reqSize, respSize int64) {
	m.Record(labels, start, end)

	if m.requestSize == nil || m.responseSize == nil {
		return
	}

	code := strconv.Itoa(labels.Code)
	m.requestSize.With(LabelDomain, labels.Domain, LabelURL, labels.URL, LabelMethod, labels.Method, LabelCode, code).Observe(float64(reqSize))
	m.responseSize.With(LabelDomain, labels.Domain, LabelURL, labels.URL, LabelMethod, labels.Method, LabelCode, code).Observe(float64(respSize))
}

// exponentialBuckets 创建指数增长的桶边界
func (m *HTTPMetrics) exponentialBuckets(start, factor float64, count int) []float64 {
	if count < 1 {
		count = 10
	}
	if start <= 0 {
		start = 1
	}
	if factor <= 1 {
		factor = 2
	}

	buckets := make([]float64, count)
	for i := range buckets {
		buckets[i] = start
		start *= factor
	}
	return buckets
}
