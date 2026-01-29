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

package application

import (
	"flag"
	"strings"
	"sync"
)

// arrayFlags 支持多值的命令行标志
type arrayFlags []string

var (
	configProtocols arrayFlags
	parseOnce       sync.Once
)

func (s *arrayFlags) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func (s *arrayFlags) String() string {
	return strings.Join(*s, ",")
}

// parseFlags 解析命令行参数（只执行一次）
func parseFlags() {
	parseOnce.Do(func() {
		flag.Var(&configProtocols, "c", "Config file list (can be specified multiple times)")
		flag.Parse()
	})
}

// getConfigProtocols 获取配置协议列表
func getConfigProtocols() []string {
	return configProtocols
}

// AddConfigProtocol 添加配置协议（用于程序化配置）
func AddConfigProtocol(protocol string) {
	configProtocols = append(configProtocols, protocol)
}
