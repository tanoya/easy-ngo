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

// Package generator 提供项目生成功能
package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config 生成器配置
type Config struct {
	ProjectName string   // 项目名称
	ModuleName  string   // Go 模块名
	OutputDir   string   // 输出目录
	Plugins     []string // 要包含的插件列表
}

// Generator 项目生成器
type Generator struct {
	config  *Config
	plugins map[string]bool
}

// New 创建新的生成器实例
func New(config *Config) *Generator {
	g := &Generator{
		config:  config,
		plugins: make(map[string]bool),
	}

	// 解析插件列表
	for _, p := range config.Plugins {
		// 支持逗号分隔的插件列表
		for _, plugin := range strings.Split(p, ",") {
			plugin = strings.TrimSpace(strings.ToLower(plugin))
			if plugin != "" {
				g.plugins[plugin] = true
			}
		}
	}

	return g
}

// Generate 生成项目
func (g *Generator) Generate() error {
	fmt.Printf("🚀 创建项目: %s\n", g.config.ProjectName)
	fmt.Printf("📁 输出目录: %s\n", g.config.OutputDir)
	fmt.Printf("📦 模块名称: %s\n", g.config.ModuleName)

	if len(g.plugins) > 0 {
		fmt.Printf("🔌 启用插件: %s\n", strings.Join(g.getPluginList(), ", "))
	}

	fmt.Println()

	// 创建目录结构
	if err := g.createDirectories(); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}

	// 生成文件
	if err := g.generateFiles(); err != nil {
		return fmt.Errorf("生成文件失败: %w", err)
	}

	g.printSuccess()
	return nil
}

// getPluginList 获取插件列表
func (g *Generator) getPluginList() []string {
	var plugins []string
	for p := range g.plugins {
		plugins = append(plugins, p)
	}
	return plugins
}

// hasPlugin 检查是否包含指定插件
func (g *Generator) hasPlugin(name string) bool {
	return g.plugins[name]
}

// createDirectories 创建目录结构
func (g *Generator) createDirectories() error {
	dirs := []string{
		"",
		"cmd",
		"internal/handler",
		"internal/service",
		"internal/repository",
		"internal/model",
		"config",
		"scripts",
	}

	for _, dir := range dirs {
		path := filepath.Join(g.config.OutputDir, dir)
		if err := os.MkdirAll(path, 0755); err != nil {
			return err
		}
	}

	return nil
}

// generateFiles 生成所有文件
func (g *Generator) generateFiles() error {
	// 生成 go.mod
	if err := g.writeFile("go.mod", g.generateGoMod()); err != nil {
		return err
	}

	// 生成主程序
	if err := g.writeFile("cmd/main.go", g.generateMainGo()); err != nil {
		return err
	}

	// 生成配置文件
	if err := g.writeFile("config/app.yaml", g.generateConfigYAML()); err != nil {
		return err
	}

	// 生成 handler
	if err := g.writeFile("internal/handler/handler.go", g.generateHandler()); err != nil {
		return err
	}

	// 生成 service
	if err := g.writeFile("internal/service/service.go", g.generateService()); err != nil {
		return err
	}

	// 生成 model
	if err := g.writeFile("internal/model/model.go", g.generateModel()); err != nil {
		return err
	}

	// 生成 repository (如果有数据库相关插件)
	if g.hasPlugin("redis") || g.hasPlugin("gorm") {
		if err := g.writeFile("internal/repository/repository.go", g.generateRepository()); err != nil {
			return err
		}
	}

	// 生成插件初始化文件
	if err := g.writeFile("internal/plugins.go", g.generatePlugins()); err != nil {
		return err
	}

	// 生成 README
	if err := g.writeFile("README.md", g.generateReadme()); err != nil {
		return err
	}

	// 生成 Makefile
	if err := g.writeFile("Makefile", g.generateMakefile()); err != nil {
		return err
	}

	return nil
}

// writeFile 写入文件
func (g *Generator) writeFile(relativePath, content string) error {
	fullPath := filepath.Join(g.config.OutputDir, relativePath)

	// 确保目录存在
	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	fmt.Printf("  📝 生成: %s\n", relativePath)
	return os.WriteFile(fullPath, []byte(content), 0644)
}

// printSuccess 打印成功信息
func (g *Generator) printSuccess() {
	fmt.Println()
	fmt.Println("✅ 项目创建成功!")
	fmt.Println()
	fmt.Println("下一步:")
	fmt.Printf("  cd %s\n", g.config.OutputDir)
	fmt.Println("  go mod tidy")
	fmt.Println("  go run cmd/main.go -c config/app.yaml")
	fmt.Println()
}
