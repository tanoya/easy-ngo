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

// Package lifecycle 提供应用生命周期管理工具
package lifecycle

import (
	"errors"
	"sync"
	"sync/atomic"
)

// Cycle 管理goroutine的生命周期
type Cycle struct {
	mu      *sync.Mutex
	wg      *sync.WaitGroup
	done    chan struct{}
	quit    chan error
	closing uint32
	waiting uint32
}

// NewCycle 创建新的生命周期管理器
func NewCycle() *Cycle {
	return &Cycle{
		mu:      &sync.Mutex{},
		wg:      &sync.WaitGroup{},
		done:    make(chan struct{}),
		quit:    make(chan error),
		closing: 0,
		waiting: 0,
	}
}

// Run 在新的goroutine中运行函数
func (c *Cycle) Run(fn func() error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.wg.Add(1)
	goWithRecover(func() {
		defer c.wg.Done()
		if err := fn(); err != nil {
			c.quit <- err
		}
	}, func(r interface{}) {
		c.quit <- errors.New("panic")
	})
}

// Done 返回一个channel，当所有goroutine完成时关闭
func (c *Cycle) Done() <-chan struct{} {
	if atomic.CompareAndSwapUint32(&c.waiting, 0, 1) {
		go func(c *Cycle) {
			c.mu.Lock()
			defer c.mu.Unlock()
			c.wg.Wait()
			close(c.done)
		}(c)
	}
	return c.done
}

// DoneAndClose 等待所有goroutine完成并关闭
func (c *Cycle) DoneAndClose() {
	<-c.Done()
	c.Close()
}

// Close 关闭生命周期管理器
func (c *Cycle) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if atomic.CompareAndSwapUint32(&c.closing, 0, 1) {
		close(c.quit)
	}
}

// Wait 返回用于等待生命周期结束的channel
func (c *Cycle) Wait() <-chan error {
	return c.quit
}

// goWithRecover 在新goroutine中运行函数，并处理panic
func goWithRecover(handler func(), recoverHandler func(r interface{})) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				if recoverHandler != nil {
					go func() {
						defer func() {
							if p := recover(); p != nil {
								// 忽略恢复处理中的panic
							}
						}()
						recoverHandler(r)
					}()
				}
			}
		}()
		handler()
	}()
}

// GoWithRecover 导出的安全goroutine启动函数
func GoWithRecover(handler func(), recoverHandler func(r interface{})) {
	goWithRecover(handler, recoverHandler)
}
