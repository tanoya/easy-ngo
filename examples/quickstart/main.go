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

// Package main 提供简单的HTTP服务器示例
package main

import (
	"net/http"

	"github.com/NetEase-Media/easy-ngo/application"
	_ "github.com/NetEase-Media/easy-ngo/application/plugins/xgin"
	"github.com/NetEase-Media/easy-ngo/application/plugins/xgin"
	"github.com/gin-gonic/gin"
)

func main() {
	// 创建应用实例
	app := application.New(
		application.WithName("quickstart-demo"),
	)

	// 启动应用，并在初始化后注册路由
	app.Run(registerRoutes)
}

// registerRoutes 注册HTTP路由
func registerRoutes() error {
	// 注册健康检查端点
	xgin.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// 注册Hello World端点
	xgin.GET("/hello", func(c *gin.Context) {
		c.String(http.StatusOK, "Hello, World!")
	})

	// 注册JSON响应端点
	xgin.GET("/api/info", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":    "easy-ngo",
			"version": "2.0.0",
			"message": "Welcome to easy-ngo!",
		})
	})

	// 注册带参数的端点
	xgin.GET("/api/greet/:name", func(c *gin.Context) {
		name := c.Param("name")
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, " + name + "!",
		})
	})

	// 注册POST端点
	xgin.POST("/api/echo", func(c *gin.Context) {
		var body map[string]interface{}
		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusOK, body)
	})

	return nil
}
