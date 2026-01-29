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

// Package xgo 提供Go执行辅助工具
package xgo

import (
	"fmt"
	"reflect"
	"runtime"

	"github.com/pkg/errors"
)

// SerialUntilError 顺序执行函数直到发生错误
// 返回一个包装函数，该函数按顺序执行所有传入的函数
// 如果任何函数返回错误，立即停止并返回该错误
func SerialUntilError(fns ...func() error) func() error {
	return func() error {
		for _, fn := range fns {
			if err := Try(fn, nil); err != nil {
				return err
			}
		}
		return nil
	}
}

// ParallelUntilError 并行执行函数，等待所有完成或发生错误
// 返回第一个发生的错误
func ParallelUntilError(fns ...func() error) func() error {
	return func() error {
		errCh := make(chan error, len(fns))
		for _, fn := range fns {
			go func(f func() error) {
				errCh <- Try(f, nil)
			}(fn)
		}

		var firstErr error
		for range fns {
			if err := <-errCh; err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}
}

// Try 执行函数并捕获panic
// cleaner 是可选的清理函数，在执行完成后调用
func Try(fn func() error, cleaner func()) (ret error) {
	if cleaner != nil {
		defer cleaner()
	}
	defer func() {
		if err := recover(); err != nil {
			_, _, line, _ := runtime.Caller(2)
			if e, ok := err.(error); ok {
				ret = e
			} else {
				ret = fmt.Errorf("%+v", err)
			}
			ret = errors.Wrap(ret, fmt.Sprintf("%s:%d", FunctionName(fn), line))
		}
	}()
	return fn()
}

// FunctionName 获取函数名称
func FunctionName(i interface{}) string {
	return runtime.FuncForPC(reflect.ValueOf(i).Pointer()).Name()
}

// ObjectName 获取对象的完整类型名称
func ObjectName(i interface{}) string {
	typ := reflect.TypeOf(i)
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	return typ.PkgPath() + "." + typ.Name()
}

// CallerName 获取调用者函数名称
func CallerName(skip int) string {
	pc, _, _, _ := runtime.Caller(skip)
	return runtime.FuncForPC(pc).Name()
}
