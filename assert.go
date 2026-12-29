// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package assert 配合标准库 testing 使用的断言库
package assert

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

var failureSprint FailureSprintFunc = DefaultFailureSprint

var failurePool = &sync.Pool{New: func() any { return &Failure{} }}

// Failure 在断言出错时输出的错误信息
type Failure struct {
	Action string         // 操作名称，比如 Equal，NotEqual 等方法名称。
	Values map[string]any // 断言出错时返回的一些额外参数
	user   []any          // 断言出错时用户反馈的额外信息
}

// FailureSprintFunc 将 [Failure] 转换成文本的函数
//
// NOTE: 可以使用此方法实现对错误信息的本地化。
type FailureSprintFunc = func(*Failure) string

func putFailure(f *Failure) {
	if len(f.user) < 16 && len(f.Values) < 16 {
		clear(f.Values)
		f.user = f.user[:0]
		failurePool.Put(f)
	}
}

// SetFailureSprintFunc 设置一个全局的转换方法
//
// 若 f 为 nil，则恢复为 [DefaultFailureSprint]。
func SetFailureSprintFunc(f FailureSprintFunc) {
	if f == nil {
		f = DefaultFailureSprint
	}
	failureSprint = f
}

// GetFailureSprintFunc 获取当前的 [FailureSprintFunc] 方法
func GetFailureSprintFunc() FailureSprintFunc { return failureSprint }

// DefaultFailureSprint 默认的 [FailureSprintFunc] 实现
func DefaultFailureSprint(f *Failure) string {
	s := strings.Builder{}
	s.WriteString(f.Action)
	s.WriteString(" 断言失败！")

	if len(f.Values) > 0 {
		keys := slices.Collect(maps.Keys(f.Values))
		slices.Sort(keys)

		s.WriteString("反馈以下参数：\n")
		for _, k := range keys {
			fmt.Fprintf(&s, "%s=%v\n", k, f.Values[k])
		}
	}

	if u := f.User(); u != "" {
		s.WriteString("用户反馈信息：")
		s.WriteString(u)
	}

	return s.String()
}

// NewFailure 声明 [Failure] 对象
//
// user 表示用户提交的反馈，其第一个元素如果是 string，那么将调用 fmt.Sprintf(user[0], user[1:]...)
// 对数据进行格式化，否则采用 fmt.Sprint(user...) 格式化数据；
// kv 表示当前错误返回的数据；
func NewFailure(action string, user []any, kv map[string]any) *Failure {
	f := failurePool.Get().(*Failure)
	f.Action = action
	f.user = user
	f.Values = kv
	return f
}

// User 返回用户提交的返馈信息
func (f *Failure) User() string {
	// NOTE: 通过函数的方式返回字符串，而不是直接在 [NewFailure] 直接处理完，可以确保在未使用的情况下无需初始化。

	if len(f.user) == 0 {
		return ""
	}

	switch v := f.user[0].(type) {
	case string:
		if len(f.user) > 1 {
			return fmt.Sprintf(v, f.user[1:]...)
		}
		return v
	default:
		return fmt.Sprint(f.user...)
	}
}
