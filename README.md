# easy-ngo

[文档地址](https://netease-media.github.io/easy-ngo-website/)

[快速使用例子](https://github.com/NetEase-Media/easy-ngo-examples)

## 什么是 `easy-ngo`

easy-ngo 是由网易传媒开发的基于 Go 语言的开发工具包，基于 easy-ngo 工具包，开发者可以快速构建高可用、大并发的应用。easy-ngo 已经在传媒内部大量使用，节省了业务开发的大量时间。

### 使用 easy-ngo 带来的好处

- **开箱即用**：用户基于 easy-ngo 直接开发代码，无需进行 SDK 的选型及适配工作
- **可观测性**：在第三方 SDK 的基础上支持了 Metrics、Tracer、Logger，用户只需要配置即可实现可观测性
- **多配置源**：支持文件、ENV、Param、Apollo 等配置源，用户可直接使用
- **中间件支持**：支持 gorm、redis、kafka、memcache、zk 等大部分的中间件 SDK，并在这些 SDK 的基础上封装了可观测性特性
- **服务框架**：支持 gin、grpc 等常用的 server，并封装了 Metrics、Tracer、Logger 等可观测性特性
- **微服务架构**：支持服务注册、服务发现、负载均衡等特性
- **可扩展性**：基于插件和 hook 机制，用户可以很方便的扩展自己想要的插件

## 项目结构

```
easy-ngo/
├── application/          # 应用核心模块
│   ├── hooks/           # 生命周期钩子
│   └── plugins/         # 插件系统
├── clients/             # 客户端库
│   ├── xfasthttp/       # HTTP 客户端
│   ├── xgorm/           # MySQL ORM
│   ├── xkafka/          # Kafka 客户端
│   ├── xmemcache/       # Memcache 客户端
│   ├── xredis/          # Redis 客户端
│   └── xzk/             # Zookeeper 客户端
├── config/              # 配置管理模块
├── internal/            # 内部工具
│   ├── lifecycle/       # 生命周期管理
│   ├── signals/         # 信号处理
│   └── xgo/             # Go 辅助函数
├── observability/       # 可观测性模块
│   ├── xlog/            # 日志
│   ├── xmetrics/        # 指标监控
│   └── xtracer/         # 链路追踪
├── server/              # HTTP 服务器模块
│   └── contrib/xgin/    # Gin 实现
└── examples/            # 示例代码
```

## 快速开始

### 方式一：使用 CLI 脚手架工具（推荐）

ngo CLI 工具可以快速生成标准化的项目结构，并自动配置所需的插件。

#### 安装 CLI 工具

```bash
go install github.com/NetEase-Media/easy-ngo/cmd/ngo@latest
```

#### 创建项目

```bash
# 创建基础项目
ngo new myproject

# 创建带 Redis 的项目
ngo new myproject --with redis

# 创建带 Redis 和 GORM 的项目
ngo new myproject --with redis --with gorm

# 或者用逗号分隔
ngo new myproject --with redis,gorm

# 创建带所有常用插件的项目
ngo new myproject --with redis,gorm,kafka

# 指定模块名和输出目录
ngo new myproject -m github.com/myorg/myproject -o ./projects/myproject
```

#### 查看可用插件

```bash
ngo list
```

可用插件：
- `gin` - HTTP 服务器 (默认包含)
- `redis` - Redis 客户端
- `gorm` - GORM 数据库 ORM
- `kafka` - Kafka 消息队列
- `memcache` - Memcache 缓存
- `zookeeper` - ZooKeeper 服务发现

#### 生成的项目结构

```
myproject/
├── cmd/
│   └── main.go          # 程序入口
├── config/
│   └── app.yaml         # 配置文件
├── internal/
│   ├── handler/         # HTTP 处理器
│   ├── service/         # 业务逻辑
│   ├── repository/      # 数据访问
│   ├── model/           # 数据模型
│   └── plugins.go       # 插件初始化
├── Makefile
├── go.mod
└── README.md
```

#### 运行项目

```bash
cd myproject
go mod tidy
go run cmd/main.go -c config/app.yaml
```

### 方式二：手动安装

```bash
go get github.com/NetEase-Media/easy-ngo
```

### 最小示例

```go
package main

import (
    "net/http"

    "github.com/NetEase-Media/easy-ngo/application"
    _ "github.com/NetEase-Media/easy-ngo/application/plugins/xgin"
    "github.com/NetEase-Media/easy-ngo/application/plugins/xgin"
    "github.com/gin-gonic/gin"
)

func main() {
    app := application.New(
        application.WithName("my-app"),
    )
    app.Run(registerRoutes)
}

func registerRoutes() error {
    xgin.GET("/hello", func(c *gin.Context) {
        c.String(http.StatusOK, "Hello, World!")
    })
    return nil
}
```

### 配置文件 (app.yaml)

```yaml
server:
  host: ""
  port: 8080
  mode: "release"

logger:
  format: "json"
  level: "info"
  console: true
```

### 运行

```bash
go run . -c ./app.yaml
```

## 核心特性

### 应用生命周期

easy-ngo 提供了完整的应用生命周期管理：

```go
app := application.New(
    application.WithName("my-app"),
    application.WithTracer(),      // 启用链路追踪
    application.WithMetrics(),     // 启用指标监控
    application.WithShutdownTimeout(30 * time.Second),
)

// 初始化并启动
app.Run(func() error {
    // 注册路由和初始化逻辑
    return nil
})
```

### 配置管理

支持多种配置源和格式：

```go
import "github.com/NetEase-Media/easy-ngo/config"

// 获取配置值
host := config.GetString("server.host")
port := config.GetInt("server.port")

// 带默认值
timeout := config.GetDurationDefault("server.timeout", 30*time.Second)

// 反序列化到结构体
var cfg ServerConfig
config.UnmarshalKey("server", &cfg)
```

### 日志

基于 Zap 的高性能日志：

```go
import "github.com/NetEase-Media/easy-ngo/observability/xlog"

xlog.Infof("Server started on port %d", port)
xlog.Errorf("Failed to connect: %v", err)
```

### 指标监控

基于 Prometheus 的指标收集：

```go
import "github.com/NetEase-Media/easy-ngo/observability/xmetrics"

counter := xmetrics.NewCounter("request_total", "method", "path")
counter.With("method", "GET", "path", "/api").Inc()

histogram := xmetrics.NewHistogram("request_duration", xmetrics.DefaultBuckets, "method")
histogram.With("method", "GET").Observe(0.5)
```

### 链路追踪

基于 OpenTelemetry 的链路追踪：

```go
import "github.com/NetEase-Media/easy-ngo/observability/xtracer"

ctx, span := xtracer.StartSpan(ctx, "operation-name")
defer span.End()
```

## 插件系统

easy-ngo 使用 hook 机制实现插件系统：

```go
import "github.com/NetEase-Media/easy-ngo/application/hooks"

func init() {
    // 初始化阶段
    hooks.RegisterInitialize(func(ctx context.Context) error {
        // 初始化逻辑
        return nil
    })

    // 启动阶段
    hooks.RegisterStarting(func(ctx context.Context) error {
        // 启动逻辑
        return nil
    })

    // 停止阶段
    hooks.RegisterStopping(func(ctx context.Context) error {
        // 清理逻辑
        return nil
    })
}
```

## 客户端

### Redis

```go
import "github.com/NetEase-Media/easy-ngo/clients/xredis"

client := xredis.New(config)
client.Set(ctx, "key", "value", time.Hour)
```

### MySQL (GORM)

```go
import "github.com/NetEase-Media/easy-ngo/clients/xgorm"

db := xgorm.New(config)
db.Create(&user)
```

### Kafka

```go
import "github.com/NetEase-Media/easy-ngo/clients/xkafka"

producer := xkafka.NewProducer(config)
producer.Send("topic", []byte("message"))
```

## 更多示例

查看 [examples](./examples) 目录获取更多示例代码。

## 微信交流群

欢迎大家扫描二维码加入我们

![微信群](https://github.com/NetEase-Media/easy-ngo-website/blob/gh-pages/images/Wechateasyngo.jpeg)

## License

[Apache License 2.0](./LICENSE)
