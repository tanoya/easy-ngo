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

package clients

import (
	"sync"
)

// Registry 客户端注册表
type Registry struct {
	mu      sync.RWMutex
	clients map[string]Client
}

// globalRegistry 全局客户端注册表
var globalRegistry = &Registry{
	clients: make(map[string]Client),
}

// Register 注册客户端
func Register(name string, client Client) {
	globalRegistry.Register(name, client)
}

// Get 获取客户端
func Get(name string) (Client, bool) {
	return globalRegistry.Get(name)
}

// MustGet 获取客户端，如果不存在则panic
func MustGet(name string) Client {
	return globalRegistry.MustGet(name)
}

// Unregister 注销客户端
func Unregister(name string) {
	globalRegistry.Unregister(name)
}

// All 返回所有已注册的客户端
func All() map[string]Client {
	return globalRegistry.All()
}

// CloseAll 关闭所有客户端
func CloseAll() error {
	return globalRegistry.CloseAll()
}

// Register 注册客户端
func (r *Registry) Register(name string, client Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clients[name] = client
}

// Get 获取客户端
func (r *Registry) Get(name string) (Client, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	client, ok := r.clients[name]
	return client, ok
}

// MustGet 获取客户端，如果不存在则panic
func (r *Registry) MustGet(name string) Client {
	client, ok := r.Get(name)
	if !ok {
		panic("client not found: " + name)
	}
	return client
}

// Unregister 注销客户端
func (r *Registry) Unregister(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.clients, name)
}

// All 返回所有已注册的客户端
func (r *Registry) All() map[string]Client {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string]Client, len(r.clients))
	for k, v := range r.clients {
		result[k] = v
	}
	return result
}

// CloseAll 关闭所有客户端
func (r *Registry) CloseAll() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var lastErr error
	for name, client := range r.clients {
		if err := client.Close(); err != nil {
			lastErr = err
		}
		delete(r.clients, name)
	}
	return lastErr
}
