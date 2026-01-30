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

// Package main 提供 ngo CLI 命令行工具
// 用于快速生成标准化的 easy-ngo 项目
package main

import (
	"fmt"
	"os"

	"github.com/NetEase-Media/easy-ngo/cmd/ngo/generator"
	"github.com/spf13/cobra"
)

var (
	version = "1.0.0"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "ngo",
		Short: "easy-ngo 项目脚手架工具",
		Long: `ngo 是 easy-ngo 框架的命令行脚手架工具。
可以快速生成标准化的项目结构，并自动配置所需的插件和组件。

示例:
  # 创建一个基础项目
  ngo new myproject

  # 创建带 Redis 插件的项目
  ngo new myproject --with redis

  # 创建带 Redis 和 GORM 插件的项目
  ngo new myproject --with redis --with gorm

  # 创建带多个插件的项目
  ngo new myproject --with redis,gorm,kafka`,
		Version: version,
	}

	// 添加子命令
	rootCmd.AddCommand(newCmd())
	rootCmd.AddCommand(listCmd())

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// newCmd 创建 new 子命令
func newCmd() *cobra.Command {
	var plugins []string
	var outputDir string
	var moduleName string

	cmd := &cobra.Command{
		Use:   "new <project-name>",
		Short: "创建新项目",
		Long: `创建一个新的 easy-ngo 项目。

可用的插件:
  - gin      : HTTP 服务器 (默认包含)
  - redis    : Redis 客户端
  - gorm     : GORM 数据库 ORM
  - kafka    : Kafka 消息队列
  - memcache : Memcache 缓存
  - zookeeper: ZooKeeper 服务发现

示例:
  ngo new myproject
  ngo new myproject --with redis
  ngo new myproject --with redis --with gorm
  ngo new myproject --with redis,gorm,kafka
  ngo new myproject -o /path/to/output -m github.com/myorg/myproject`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := args[0]

			// 如果没有指定模块名，使用项目名
			if moduleName == "" {
				moduleName = projectName
			}

			// 如果没有指定输出目录，使用当前目录下的项目名
			if outputDir == "" {
				outputDir = projectName
			}

			// 创建生成器配置
			config := &generator.Config{
				ProjectName: projectName,
				ModuleName:  moduleName,
				OutputDir:   outputDir,
				Plugins:     plugins,
			}

			// 生成项目
			gen := generator.New(config)
			return gen.Generate()
		},
	}

	cmd.Flags().StringArrayVarP(&plugins, "with", "w", nil, "要包含的插件 (可多次指定或用逗号分隔)")
	cmd.Flags().StringVarP(&outputDir, "output", "o", "", "输出目录 (默认为项目名)")
	cmd.Flags().StringVarP(&moduleName, "module", "m", "", "Go 模块名 (默认为项目名)")

	return cmd
}

// listCmd 创建 list 子命令
func listCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "列出可用的插件",
		Long:  "列出所有可用的插件及其说明",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("可用的插件:")
			fmt.Println()
			fmt.Printf("  %-12s %s\n", "插件名", "说明")
			fmt.Printf("  %-12s %s\n", "------", "----")
			fmt.Printf("  %-12s %s\n", "gin", "HTTP 服务器 (Gin 框架，默认包含)")
			fmt.Printf("  %-12s %s\n", "redis", "Redis 客户端 (支持单机/集群/哨兵模式)")
			fmt.Printf("  %-12s %s\n", "gorm", "GORM 数据库 ORM (支持 MySQL 等)")
			fmt.Printf("  %-12s %s\n", "kafka", "Kafka 消息队列 (生产者/消费者)")
			fmt.Printf("  %-12s %s\n", "memcache", "Memcache 分布式缓存")
			fmt.Printf("  %-12s %s\n", "zookeeper", "ZooKeeper 服务发现")
			fmt.Println()
			fmt.Println("使用示例:")
			fmt.Println("  ngo new myproject --with redis --with gorm")
			fmt.Println("  ngo new myproject --with redis,gorm,kafka")
		},
	}
}
