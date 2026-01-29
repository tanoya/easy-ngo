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
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/NetEase-Media/easy-ngo/application/hooks"
	"github.com/NetEase-Media/easy-ngo/observability/xlog"
	"github.com/NetEase-Media/easy-ngo/observability/xlog/contrib/xstdout"
	"github.com/NetEase-Media/easy-ngo/observability/xlog/contrib/xzap"
	"github.com/NetEase-Media/easy-ngo/observability/xmetrics"
	"github.com/NetEase-Media/easy-ngo/observability/xmetrics/contrib/xprometheus"
	"github.com/NetEase-Media/easy-ngo/observability/xtracer"

	"github.com/NetEase-Media/easy-ngo/config"
	"github.com/NetEase-Media/easy-ngo/internal/lifecycle"
	"github.com/NetEase-Media/easy-ngo/internal/signals"
	"github.com/NetEase-Media/easy-ngo/internal/xgo"
	"github.com/fatih/color"
	"golang.org/x/sync/errgroup"
)

// Status 表示应用程序的运行状态
type Status string

const (
	StatusInitialize Status = "Initialize" // 初始化中
	StatusStarting   Status = "Starting"   // 启动中
	StatusRunning    Status = "Running"    // 运行中
	StatusStopping   Status = "Stopping"   // 停止中
	StatusOnline     Status = "Online"     // 在线
	StatusOffline    Status = "Offline"    // 离线
	StatusUnknown    Status = "Unknown"    // 未知
)

// ConfigKey 配置键常量
type ConfigKey string

const (
	ConfigKeyLogger  ConfigKey = "logger"  // 日志配置键
	ConfigKeyTracer  ConfigKey = "tracer"  // 追踪配置键
	ConfigKeyMetrics ConfigKey = "metrics" // 指标配置键
)

// Option 应用程序配置选项
type Option func(*Application)

// Application 应用程序核心结构
type Application struct {
	name   string // 应用名称
	status Status // 当前状态

	initOnce  sync.Once // 保证初始化只执行一次
	startOnce sync.Once // 保证启动只执行一次
	stopOnce  sync.Once // 保证停止只执行一次

	cycle   *lifecycle.Cycle // 生命周期管理
	smu     *sync.RWMutex    // 读写锁
	stopped chan struct{}    // 停止信号通道

	enableTracer  bool // 是否启用链路追踪
	enableMetrics bool // 是否启用指标监控

	shutdownTimeout time.Duration // 关闭超时时间
	startupTimeout  time.Duration // 启动超时时间
}

// WithName 设置应用名称
func WithName(name string) Option {
	return func(app *Application) {
		app.name = name
	}
}

// WithTracer 启用链路追踪
func WithTracer() Option {
	return func(app *Application) {
		app.enableTracer = true
	}
}

// WithMetrics 启用指标监控
func WithMetrics() Option {
	return func(app *Application) {
		app.enableMetrics = true
	}
}

// WithShutdownTimeout 设置关闭超时时间
func WithShutdownTimeout(timeout time.Duration) Option {
	return func(app *Application) {
		app.shutdownTimeout = timeout
	}
}

// WithStartupTimeout 设置启动超时时间
func WithStartupTimeout(timeout time.Duration) Option {
	return func(app *Application) {
		app.startupTimeout = timeout
	}
}

// New 创建新的应用程序实例
func New(opts ...Option) *Application {
	app := &Application{
		name:            "easy-ngo",
		status:          StatusUnknown,
		cycle:           lifecycle.NewCycle(),
		smu:             &sync.RWMutex{},
		stopped:         make(chan struct{}),
		shutdownTimeout: 30 * time.Second,
		startupTimeout:  30 * time.Second,
	}

	for _, opt := range opts {
		opt(app)
	}

	return app
}

// Default 创建默认配置的应用程序实例
func Default() *Application {
	return New()
}

// Name 返回应用名称
func (app *Application) Name() string {
	return app.name
}

// Status 返回当前状态
func (app *Application) Status() Status {
	app.smu.RLock()
	defer app.smu.RUnlock()
	return app.status
}

// setStatus 设置状态
func (app *Application) setStatus(status Status) {
	app.smu.Lock()
	defer app.smu.Unlock()
	app.status = status
}

// EnableTracer 启用链路追踪（链式调用）
func (app *Application) EnableTracer() *Application {
	app.enableTracer = true
	return app
}

// EnableMetrics 启用指标监控（链式调用）
func (app *Application) EnableMetrics() *Application {
	app.enableMetrics = true
	return app
}

// Init 初始化应用程序
func (app *Application) Init(fns ...func() error) error {
	var err error
	app.initOnce.Do(func() {
		// 初始化标准输出并打印Banner
		app.initStdoutAndPrintBanner()

		// 设置应用状态为初始化中
		app.setStatus(StatusInitialize)

		// 初始化命令行参数
		parseFlags()

		// 初始化配置文件
		if err = app.initConfig(); err != nil {
			xlog.Errorf("init config error: %v", err.Error())
			return
		}

		// 初始化全局日志
		if err = app.initLogger(); err != nil {
			xlog.Errorf("init logger error: %v", err.Error())
			return
		}

		// 初始化Metrics
		if err = app.initMetrics(); err != nil {
			xlog.Errorf("init metrics error: %v", err.Error())
			return
		}

		// 初始化Tracer
		if err = app.initTracer(); err != nil {
			xlog.Errorf("init tracer error: %v", err.Error())
			return
		}

		// 执行初始化阶段的插件
		ctx := context.Background()
		fs := hooks.GetHooks(hooks.PhaseInitialize)
		for i := range fs {
			if hookErr := fs[i](ctx); hookErr != nil {
				err = hookErr
				xlog.Errorf("init plugins error: %v", hookErr.Error())
				return
			}
		}

		// 执行用户自定义初始化函数
		err = xgo.SerialUntilError(fns...)()
	})
	return err
}

// Start 启动应用程序
func (app *Application) Start(fns ...func() error) error {
	var err error
	app.startOnce.Do(func() {
		// 如果App状态为Unknown，说明没有执行过Init，需要先执行Init
		if app.Status() == StatusUnknown {
			if err = app.Init(fns...); err != nil {
				return
			}
		}

		app.setStatus(StatusStarting)
		app.cycle.Run(app.startPlugins)
		app.waitSignals()
		app.setStatus(StatusRunning)

		xlog.Infof("easy-ngo [%s] start success!", app.name)

		if cycleErr := <-app.cycle.Wait(); cycleErr != nil {
			xlog.Errorf("easy-ngo shutdown with error[%s]", cycleErr.Error())
			return
		}

		xlog.Infof("shutdown easy-ngo!")
	})
	return err
}

// Run 是 Start 的别名，提供更简洁的API
func (app *Application) Run(fns ...func() error) error {
	return app.Start(fns...)
}

// startPlugins 启动所有插件
func (app *Application) startPlugins() error {
	app.smu.Lock()
	defer app.smu.Unlock()

	var eg errgroup.Group
	ctx, cancel := context.WithTimeout(context.Background(), app.startupTimeout)
	defer cancel()

	go func() {
		<-app.stopped
		cancel()
	}()

	fs := hooks.GetHooks(hooks.PhaseStarting)
	for _, f := range fs {
		fn := f // 捕获变量
		eg.Go(func() error {
			return fn(ctx)
		})
	}

	return eg.Wait()
}

// waitSignals 等待系统信号
func (app *Application) waitSignals() {
	app.smu.Lock()
	defer app.smu.Unlock()
	signals.Shutdown(func(grace bool) {
		xlog.Infof("easy-ngo Stopping!")
		_ = app.Shutdown()
		xlog.Infof("easy-ngo Stopped!")
	})
}

// Shutdown 关闭应用程序
func (app *Application) Shutdown() error {
	var err error
	app.stopOnce.Do(func() {
		var eg errgroup.Group
		ctx, cancel := context.WithTimeout(context.Background(), app.shutdownTimeout)
		defer cancel()

		// 发送停止信号
		select {
		case app.stopped <- struct{}{}:
		default:
		}

		// 执行停止阶段的钩子
		fs := hooks.GetHooks(hooks.PhaseStopping)
		for _, f := range fs {
			fn := f // 捕获变量
			eg.Go(func() error {
				return fn(ctx)
			})
		}

		err = eg.Wait()
		app.cycle.Close()
		app.setStatus(StatusOffline)
	})
	return err
}

// initTracer 初始化链路追踪
func (app *Application) initTracer() error {
	if !app.enableTracer {
		return nil
	}

	tracerConfig := xtracer.DefaultConfig()
	if err := config.UnmarshalKey(string(ConfigKeyTracer), tracerConfig); err != nil {
		return fmt.Errorf("unmarshal tracer config: %w", err)
	}

	provider := xtracer.New(tracerConfig)
	xtracer.WithVendor(provider)
	return nil
}

// initMetrics 初始化指标监控
func (app *Application) initMetrics() error {
	if !app.enableMetrics {
		return nil
	}

	metricsConfig := xprometheus.DefaultConfig()
	if err := config.UnmarshalKey(string(ConfigKeyMetrics), metricsConfig); err != nil {
		return fmt.Errorf("unmarshal metrics config: %w", err)
	}

	provider := xprometheus.NewProvider(metricsConfig)
	xmetrics.WithVendor(provider)

	server := xprometheus.NewServer(metricsConfig)
	go server.Start()
	return nil
}

// initLogger 初始化日志
func (app *Application) initLogger() error {
	if !config.Exists(string(ConfigKeyLogger)) {
		return nil
	}

	logConfig := xzap.DefaultConfig()
	if err := config.UnmarshalKey(string(ConfigKeyLogger), logConfig); err != nil {
		return fmt.Errorf("unmarshal logger config: %w", err)
	}

	if logConfig == nil {
		return nil
	}

	logger, err := xzap.New(logConfig)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}

	xlog.WithVendor(logger)
	return nil
}

// initConfig 初始化配置
func (app *Application) initConfig() error {
	conf := config.New()
	if err := conf.Init(getConfigProtocols()...); err != nil {
		return fmt.Errorf("init config: %w", err)
	}
	config.WithConfig(conf)
	return nil
}

// initStdoutAndPrintBanner 初始化标准输出并打印Banner
func (app *Application) initStdoutAndPrintBanner() {
	var logger xlog.Logger = xstdout.New()
	xlog.WithVendor(logger)

	const banner = `
	######   ##    ####  #   #       #    #  ####   ####  
	#       #  #  #       # #        ##   # #    # #    # 
	#####  #    #  ####    #   ##### # #  # #      #    # 
	#      ######      #   #         #  # # #  ### #    # 
	#      #    # #    #   #         #   ## #    # #    # 
	###### #    #  ####    #         #    #  ####   ####  

 Welcome to easy-ngo, starting application ...
`
	xlog.Infof(color.GreenString(banner))
}
