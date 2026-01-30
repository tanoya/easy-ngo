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

package generator

import (
	"fmt"
	"strings"
)

// generateGoMod 生成 go.mod 文件
func (g *Generator) generateGoMod() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("module %s\n\n", g.config.ModuleName))
	sb.WriteString("go 1.21\n\n")
	sb.WriteString("require (\n")
	sb.WriteString("\tgithub.com/NetEase-Media/easy-ngo v1.0.0\n")

	// 根据插件添加依赖
	if g.hasPlugin("gin") || true { // gin 默认包含
		sb.WriteString("\tgithub.com/gin-gonic/gin v1.9.1\n")
	}
	if g.hasPlugin("redis") {
		sb.WriteString("\tgithub.com/go-redis/redis/v8 v8.11.5\n")
	}
	if g.hasPlugin("gorm") {
		sb.WriteString("\tgorm.io/gorm v1.25.5\n")
		sb.WriteString("\tgorm.io/driver/mysql v1.5.2\n")
	}
	if g.hasPlugin("kafka") {
		sb.WriteString("\tgithub.com/segmentio/kafka-go v0.4.45\n")
	}
	if g.hasPlugin("memcache") {
		sb.WriteString("\tgithub.com/bradfitz/gomemcache v0.0.0-20230905024940-24af94b03874\n")
	}
	if g.hasPlugin("zookeeper") {
		sb.WriteString("\tgithub.com/go-zookeeper/zk v1.0.3\n")
	}

	sb.WriteString(")\n")

	return sb.String()
}

// generateMainGo 生成主程序文件
func (g *Generator) generateMainGo() string {
	var sb strings.Builder

	sb.WriteString(`// Package main 是应用程序的入口
package main

import (
	"net/http"

	"github.com/NetEase-Media/easy-ngo/application"
	_ "github.com/NetEase-Media/easy-ngo/application/plugins/xgin"
	"github.com/NetEase-Media/easy-ngo/application/plugins/xgin"
	"github.com/gin-gonic/gin"

`)

	// 添加插件导入
	sb.WriteString(fmt.Sprintf("\t\"%s/internal\"\n", g.config.ModuleName))
	sb.WriteString(fmt.Sprintf("\t\"%s/internal/handler\"\n", g.config.ModuleName))

	sb.WriteString(`)

func main() {
	// 创建应用实例
	app := application.New(
`)
	sb.WriteString(fmt.Sprintf("\t\tapplication.WithName(\"%s\"),\n", g.config.ProjectName))
	sb.WriteString(`	)

	// 初始化插件和客户端
	internal.InitPlugins()

	// 启动应用，并在初始化后注册路由
	app.Run(registerRoutes)
}

// registerRoutes 注册HTTP路由
func registerRoutes() error {
	h := handler.New()

	// 健康检查
	xgin.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// API 路由组
	api := xgin.Group("/api/v1")
	{
		// 示例接口
		api.GET("/hello", h.Hello)
		api.GET("/info", h.Info)
`)

	// 根据插件添加示例路由
	if g.hasPlugin("redis") {
		sb.WriteString(`
		// Redis 示例
		api.GET("/cache/:key", h.GetCache)
		api.POST("/cache", h.SetCache)
`)
	}

	if g.hasPlugin("gorm") {
		sb.WriteString(`
		// 数据库示例
		api.GET("/users", h.ListUsers)
		api.GET("/users/:id", h.GetUser)
		api.POST("/users", h.CreateUser)
`)
	}

	sb.WriteString(`	}

	return nil
}
`)

	return sb.String()
}

// generateConfigYAML 生成配置文件
func (g *Generator) generateConfigYAML() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf(`# %s 配置文件

# 应用配置
ngo:
  name: "%s"
  mode: debug

# HTTP 服务器配置
servers:
  http:
    port: 8080
    read_timeout: 30s
    write_timeout: 30s

# 日志配置
log:
  level: info
  format: json
  output: stdout

# 指标监控配置
metrics:
  enabled: true
  port: 9090
  path: /metrics

# 链路追踪配置
tracer:
  enabled: false
  exporter: stdout
`, g.config.ProjectName, g.config.ProjectName))

	// Redis 配置
	if g.hasPlugin("redis") {
		sb.WriteString(`
# Redis 配置
redis:
  default:
    addr: "127.0.0.1:6379"
    password: ""
    db: 0
    pool_size: 10
    min_idle_conns: 5
    dial_timeout: 5s
    read_timeout: 3s
    write_timeout: 3s
`)
	}

	// GORM 配置
	if g.hasPlugin("gorm") {
		sb.WriteString(`
# 数据库配置
database:
  default:
    type: mysql
    url: "root:password@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
    max_idle_conns: 10
    max_open_conns: 100
    conn_max_lifetime: 1h
    conn_max_idle_time: 10m
    log_level: info
`)
	}

	// Kafka 配置
	if g.hasPlugin("kafka") {
		sb.WriteString(`
# Kafka 配置
kafka:
  brokers:
    - "127.0.0.1:9092"
  producer:
    topic: "my-topic"
    batch_size: 100
    batch_timeout: 1s
  consumer:
    topic: "my-topic"
    group_id: "my-group"
    min_bytes: 10KB
    max_bytes: 10MB
`)
	}

	// Memcache 配置
	if g.hasPlugin("memcache") {
		sb.WriteString(`
# Memcache 配置
memcache:
  servers:
    - "127.0.0.1:11211"
  timeout: 100ms
  max_idle_conns: 10
`)
	}

	// ZooKeeper 配置
	if g.hasPlugin("zookeeper") {
		sb.WriteString(`
# ZooKeeper 配置
zookeeper:
  servers:
    - "127.0.0.1:2181"
  session_timeout: 5s
  root_path: "/services"
`)
	}

	return sb.String()
}

// generateHandler 生成 handler 文件
func (g *Generator) generateHandler() string {
	var sb strings.Builder

	sb.WriteString(`// Package handler 处理 HTTP 请求
package handler

import (
	"net/http"
`)

	if g.hasPlugin("gorm") {
		sb.WriteString("\t\"strconv\"\n")
	}

	sb.WriteString(`
	"github.com/gin-gonic/gin"
`)

	sb.WriteString(fmt.Sprintf("\t\"%s/internal/service\"\n", g.config.ModuleName))

	if g.hasPlugin("gorm") {
		sb.WriteString(fmt.Sprintf("\t\"%s/internal/model\"\n", g.config.ModuleName))
	}

	sb.WriteString(`)

// Handler HTTP 请求处理器
type Handler struct {
	svc *service.Service
}

// New 创建 Handler 实例
func New() *Handler {
	return &Handler{
		svc: service.New(),
	}
}

// Hello 示例接口
func (h *Handler) Hello(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello, World!",
	})
}

// Info 获取应用信息
func (h *Handler) Info(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
`)
	sb.WriteString(fmt.Sprintf("\t\t\"name\":    \"%s\",\n", g.config.ProjectName))
	sb.WriteString(`		"version": "1.0.0",
	})
}
`)

	// Redis 相关 handler
	if g.hasPlugin("redis") {
		sb.WriteString(`
// GetCache 获取缓存
func (h *Handler) GetCache(c *gin.Context) {
	key := c.Param("key")
	value, err := h.svc.GetCache(c.Request.Context(), key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"key":   key,
		"value": value,
	})
}

// SetCache 设置缓存
func (h *Handler) SetCache(c *gin.Context) {
	var req struct {
		Key   string ` + "`json:\"key\"`" + `
		Value string ` + "`json:\"value\"`" + `
		TTL   int    ` + "`json:\"ttl\"`" + ` // 过期时间(秒)
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.SetCache(c.Request.Context(), req.Key, req.Value, req.TTL); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
`)
	}

	// GORM 相关 handler
	if g.hasPlugin("gorm") {
		sb.WriteString(`
// ListUsers 获取用户列表
func (h *Handler) ListUsers(c *gin.Context) {
	users, err := h.svc.ListUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

// GetUser 获取用户详情
func (h *Handler) GetUser(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	user, err := h.svc.GetUser(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, user)
}

// CreateUser 创建用户
func (h *Handler) CreateUser(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.CreateUser(c.Request.Context(), &user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, user)
}
`)
	}

	return sb.String()
}

// generateService 生成 service 文件
func (g *Generator) generateService() string {
	var sb strings.Builder

	sb.WriteString(`// Package service 业务逻辑层
package service

import (
	"context"
`)

	if g.hasPlugin("redis") {
		sb.WriteString("\t\"time\"\n")
	}

	sb.WriteString(fmt.Sprintf("\n\t\"%s/internal/repository\"\n", g.config.ModuleName))

	if g.hasPlugin("gorm") {
		sb.WriteString(fmt.Sprintf("\t\"%s/internal/model\"\n", g.config.ModuleName))
	}

	sb.WriteString(`)

// Service 业务服务
type Service struct {
	repo *repository.Repository
}

// New 创建 Service 实例
func New() *Service {
	return &Service{
		repo: repository.New(),
	}
}
`)

	// Redis 相关 service
	if g.hasPlugin("redis") {
		sb.WriteString(`
// GetCache 获取缓存
func (s *Service) GetCache(ctx context.Context, key string) (string, error) {
	return s.repo.GetCache(ctx, key)
}

// SetCache 设置缓存
func (s *Service) SetCache(ctx context.Context, key, value string, ttlSeconds int) error {
	ttl := time.Duration(ttlSeconds) * time.Second
	if ttlSeconds <= 0 {
		ttl = 0 // 不设置过期时间
	}
	return s.repo.SetCache(ctx, key, value, ttl)
}
`)
	}

	// GORM 相关 service
	if g.hasPlugin("gorm") {
		sb.WriteString(`
// ListUsers 获取用户列表
func (s *Service) ListUsers(ctx context.Context) ([]model.User, error) {
	return s.repo.ListUsers(ctx)
}

// GetUser 获取用户
func (s *Service) GetUser(ctx context.Context, id uint) (*model.User, error) {
	return s.repo.GetUser(ctx, id)
}

// CreateUser 创建用户
func (s *Service) CreateUser(ctx context.Context, user *model.User) error {
	return s.repo.CreateUser(ctx, user)
}
`)
	}

	return sb.String()
}

// generateModel 生成 model 文件
func (g *Generator) generateModel() string {
	var sb strings.Builder

	sb.WriteString(`// Package model 数据模型定义
package model

`)

	if g.hasPlugin("gorm") {
		sb.WriteString(`import "time"

// User 用户模型
type User struct {
	ID        uint      ` + "`json:\"id\" gorm:\"primaryKey\"`" + `
	Name      string    ` + "`json:\"name\" gorm:\"size:100;not null\"`" + `
	Email     string    ` + "`json:\"email\" gorm:\"size:255;uniqueIndex\"`" + `
	Age       int       ` + "`json:\"age\"`" + `
	CreatedAt time.Time ` + "`json:\"created_at\"`" + `
	UpdatedAt time.Time ` + "`json:\"updated_at\"`" + `
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
`)
	} else {
		sb.WriteString(`// 在此定义数据模型
`)
	}

	return sb.String()
}

// generateRepository 生成 repository 文件
func (g *Generator) generateRepository() string {
	var sb strings.Builder

	sb.WriteString(`// Package repository 数据访问层
package repository

import (
	"context"
`)

	if g.hasPlugin("redis") {
		sb.WriteString("\t\"time\"\n")
	}

	sb.WriteString("\n")

	if g.hasPlugin("gorm") {
		sb.WriteString(fmt.Sprintf("\t\"%s/internal/model\"\n", g.config.ModuleName))
	}

	sb.WriteString(fmt.Sprintf("\t\"%s/internal\"\n", g.config.ModuleName))

	sb.WriteString(`)

// Repository 数据仓库
type Repository struct{}

// New 创建 Repository 实例
func New() *Repository {
	return &Repository{}
}
`)

	// Redis 相关 repository
	if g.hasPlugin("redis") {
		sb.WriteString(`
// GetCache 获取缓存
func (r *Repository) GetCache(ctx context.Context, key string) (string, error) {
	return internal.RedisClient().Get(ctx, key).Result()
}

// SetCache 设置缓存
func (r *Repository) SetCache(ctx context.Context, key, value string, ttl time.Duration) error {
	return internal.RedisClient().Set(ctx, key, value, ttl).Err()
}
`)
	}

	// GORM 相关 repository
	if g.hasPlugin("gorm") {
		sb.WriteString(`
// ListUsers 获取用户列表
func (r *Repository) ListUsers(ctx context.Context) ([]model.User, error) {
	var users []model.User
	err := internal.DB().WithContext(ctx).Find(&users).Error
	return users, err
}

// GetUser 获取用户
func (r *Repository) GetUser(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := internal.DB().WithContext(ctx).First(&user, id).Error
	return &user, err
}

// CreateUser 创建用户
func (r *Repository) CreateUser(ctx context.Context, user *model.User) error {
	return internal.DB().WithContext(ctx).Create(user).Error
}
`)
	}

	return sb.String()
}

// generatePlugins 生成插件初始化文件
func (g *Generator) generatePlugins() string {
	var sb strings.Builder

	sb.WriteString(`// Package internal 内部初始化代码
package internal

import (
`)

	// 收集需要的 imports
	needContext := g.hasPlugin("redis")
	needConfig := g.hasPlugin("redis") || g.hasPlugin("gorm") || g.hasPlugin("kafka")

	if needContext {
		sb.WriteString("\t\"context\"\n")
	}
	sb.WriteString("\n")

	if g.hasPlugin("redis") {
		sb.WriteString("\t\"github.com/NetEase-Media/easy-ngo/clients/xredis\"\n")
		sb.WriteString("\t\"github.com/go-redis/redis/v8\"\n")
	}

	if g.hasPlugin("gorm") {
		sb.WriteString("\t\"github.com/NetEase-Media/easy-ngo/clients/xgorm\"\n")
		sb.WriteString("\t\"gorm.io/gorm\"\n")
	}

	if g.hasPlugin("kafka") {
		sb.WriteString("\t\"github.com/NetEase-Media/easy-ngo/clients/xkafka\"\n")
	}

	if needConfig {
		sb.WriteString("\t\"github.com/NetEase-Media/easy-ngo/config\"\n")
	}

	sb.WriteString(`)

var (
`)

	if g.hasPlugin("redis") {
		sb.WriteString("\tredisClient *xredis.RedisContainer\n")
	}
	if g.hasPlugin("gorm") {
		sb.WriteString("\tdbClient *xgorm.Client\n")
	}
	if g.hasPlugin("kafka") {
		sb.WriteString("\tkafkaProducer *xkafka.Producer\n")
		sb.WriteString("\tkafkaConsumer *xkafka.Consumer\n")
	}

	sb.WriteString(`)

// InitPlugins 初始化所有插件
func InitPlugins() {
`)

	if g.hasPlugin("redis") {
		sb.WriteString(`	// 初始化 Redis
	initRedis()
`)
	}

	if g.hasPlugin("gorm") {
		sb.WriteString(`	// 初始化数据库
	initDatabase()
`)
	}

	if g.hasPlugin("kafka") {
		sb.WriteString(`	// 初始化 Kafka
	initKafka()
`)
	}

	sb.WriteString(`}
`)

	// Redis 初始化
	if g.hasPlugin("redis") {
		sb.WriteString(`
// initRedis 初始化 Redis 客户端
func initRedis() {
	cfg := &xredis.Config{
		ConnType:     xredis.RedisTypeClient,
		Addr:         config.GetStringDefault("redis.default.addr", "127.0.0.1:6379"),
		Password:     config.GetString("redis.default.password"),
		DB:           config.GetIntDefault("redis.default.db", 0),
		PoolSize:     config.GetIntDefault("redis.default.pool_size", 10),
		MinIdleConns: config.GetIntDefault("redis.default.min_idle_conns", 5),
	}

	var err error
	redisClient, err = xredis.New(cfg)
	if err != nil {
		panic("failed to init redis: " + err.Error())
	}

	// 测试连接
	if err := redisClient.Ping(context.Background()).Err(); err != nil {
		panic("failed to ping redis: " + err.Error())
	}
}

// RedisClient 获取 Redis 客户端
func RedisClient() redis.Cmdable {
	return redisClient.Redis
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() error {
	if redisClient != nil {
		return redisClient.Close()
	}
	return nil
}
`)
	}

	// GORM 初始化
	if g.hasPlugin("gorm") {
		sb.WriteString(`
// initDatabase 初始化数据库连接
func initDatabase() {
	cfg := &xgorm.Config{
		Type:            config.GetStringDefault("database.default.type", "mysql"),
		Url:             config.GetString("database.default.url"),
		MaxIdleCons:     config.GetIntDefault("database.default.max_idle_conns", 10),
		MaxOpenCons:     config.GetIntDefault("database.default.max_open_conns", 100),
	}

	dbClient = xgorm.New(cfg)
	if err := dbClient.Init(); err != nil {
		panic("failed to init database: " + err.Error())
	}
}

// DB 获取数据库实例
func DB() *gorm.DB {
	return dbClient.DB
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	if dbClient != nil {
		return dbClient.DisConnect()
	}
	return nil
}
`)
	}

	// Kafka 初始化
	if g.hasPlugin("kafka") {
		sb.WriteString(`
// initKafka 初始化 Kafka
func initKafka() {
	// 初始化生产者
	producerCfg := &xkafka.ProducerConfig{
		Brokers: config.GetStringSlice("kafka.brokers"),
		Topic:   config.GetString("kafka.producer.topic"),
	}
	kafkaProducer = xkafka.NewProducer(producerCfg)

	// 初始化消费者
	consumerCfg := &xkafka.ConsumerConfig{
		Brokers: config.GetStringSlice("kafka.brokers"),
		Topic:   config.GetString("kafka.consumer.topic"),
		GroupID: config.GetString("kafka.consumer.group_id"),
	}
	kafkaConsumer = xkafka.NewConsumer(consumerCfg)
}

// KafkaProducer 获取 Kafka 生产者
func KafkaProducer() *xkafka.Producer {
	return kafkaProducer
}

// KafkaConsumer 获取 Kafka 消费者
func KafkaConsumer() *xkafka.Consumer {
	return kafkaConsumer
}
`)
	}

	return sb.String()
}

// generateReadme 生成 README 文件
func (g *Generator) generateReadme() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("# %s\n\n", g.config.ProjectName))
	sb.WriteString("基于 easy-ngo 框架生成的项目。\n\n")

	sb.WriteString("## 快速开始\n\n")
	sb.WriteString("```bash\n")
	sb.WriteString("# 安装依赖\n")
	sb.WriteString("go mod tidy\n\n")
	sb.WriteString("# 运行项目\n")
	sb.WriteString("go run cmd/main.go -c config/app.yaml\n")
	sb.WriteString("```\n\n")

	sb.WriteString("## 项目结构\n\n")
	sb.WriteString("```\n")
	sb.WriteString(fmt.Sprintf("%s/\n", g.config.ProjectName))
	sb.WriteString("├── cmd/\n")
	sb.WriteString("│   └── main.go          # 程序入口\n")
	sb.WriteString("├── config/\n")
	sb.WriteString("│   └── app.yaml         # 配置文件\n")
	sb.WriteString("├── internal/\n")
	sb.WriteString("│   ├── handler/         # HTTP 处理器\n")
	sb.WriteString("│   ├── service/         # 业务逻辑\n")
	sb.WriteString("│   ├── repository/      # 数据访问\n")
	sb.WriteString("│   ├── model/           # 数据模型\n")
	sb.WriteString("│   └── plugins.go       # 插件初始化\n")
	sb.WriteString("├── go.mod\n")
	sb.WriteString("└── README.md\n")
	sb.WriteString("```\n\n")

	sb.WriteString("## 包含的组件\n\n")
	sb.WriteString("- **HTTP 服务器**: Gin 框架\n")

	if g.hasPlugin("redis") {
		sb.WriteString("- **Redis**: 缓存和键值存储\n")
	}
	if g.hasPlugin("gorm") {
		sb.WriteString("- **GORM**: 数据库 ORM\n")
	}
	if g.hasPlugin("kafka") {
		sb.WriteString("- **Kafka**: 消息队列\n")
	}
	if g.hasPlugin("memcache") {
		sb.WriteString("- **Memcache**: 分布式缓存\n")
	}
	if g.hasPlugin("zookeeper") {
		sb.WriteString("- **ZooKeeper**: 服务发现\n")
	}

	sb.WriteString("\n## API 接口\n\n")
	sb.WriteString("| 方法 | 路径 | 说明 |\n")
	sb.WriteString("|------|------|------|\n")
	sb.WriteString("| GET | /health | 健康检查 |\n")
	sb.WriteString("| GET | /api/v1/hello | Hello World |\n")
	sb.WriteString("| GET | /api/v1/info | 应用信息 |\n")

	if g.hasPlugin("redis") {
		sb.WriteString("| GET | /api/v1/cache/:key | 获取缓存 |\n")
		sb.WriteString("| POST | /api/v1/cache | 设置缓存 |\n")
	}

	if g.hasPlugin("gorm") {
		sb.WriteString("| GET | /api/v1/users | 用户列表 |\n")
		sb.WriteString("| GET | /api/v1/users/:id | 用户详情 |\n")
		sb.WriteString("| POST | /api/v1/users | 创建用户 |\n")
	}

	sb.WriteString("\n## 配置说明\n\n")
	sb.WriteString("配置文件位于 `config/app.yaml`，请根据实际环境修改配置。\n")

	return sb.String()
}

// generateMakefile 生成 Makefile
func (g *Generator) generateMakefile() string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf(".PHONY: build run test clean\n\n"))
	sb.WriteString(fmt.Sprintf("APP_NAME := %s\n", g.config.ProjectName))
	sb.WriteString("BUILD_DIR := build\n\n")

	sb.WriteString("# 构建\n")
	sb.WriteString("build:\n")
	sb.WriteString("\t@mkdir -p $(BUILD_DIR)\n")
	sb.WriteString("\tgo build -o $(BUILD_DIR)/$(APP_NAME) cmd/main.go\n\n")

	sb.WriteString("# 运行\n")
	sb.WriteString("run:\n")
	sb.WriteString("\tgo run cmd/main.go -c config/app.yaml\n\n")

	sb.WriteString("# 测试\n")
	sb.WriteString("test:\n")
	sb.WriteString("\tgo test -v ./...\n\n")

	sb.WriteString("# 清理\n")
	sb.WriteString("clean:\n")
	sb.WriteString("\trm -rf $(BUILD_DIR)\n\n")

	sb.WriteString("# 格式化\n")
	sb.WriteString("fmt:\n")
	sb.WriteString("\tgo fmt ./...\n\n")

	sb.WriteString("# 检查\n")
	sb.WriteString("lint:\n")
	sb.WriteString("\tgolangci-lint run ./...\n")

	return sb.String()
}
