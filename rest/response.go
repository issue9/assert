// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rest

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"

	"github.com/issue9/assert/v6"
	"github.com/issue9/assert/v6/internal"
)

// Response 测试请求的返回结构
type Response struct {
	resp *http.Response
	a    *assert.Assertion
	body []byte
}

// Do 执行请求操作
func (req *Request) Do() *Response {
	req.a.TB().Helper()

	r := req.Request()
	if r == nil {
		return &Response{a: req.a}
	}

	var err error
	var resp *http.Response
	if req.h != nil {
		w := httptest.NewRecorder()
		req.h.ServeHTTP(w, r)
		resp = w.Result()
	} else {
		resp, err = req.client.Do(r)
		req.a.NotError(err).NotNil(resp)
	}

	if resp == nil {
		return &Response{
			a: req.a,
		}
	}

	var bs []byte
	if resp.Body != nil {
		bs, err = io.ReadAll(resp.Body)
		req.a.NotError(err)
		req.a.NotError(resp.Body.Close())
	}

	return &Response{
		a:    req.a,
		resp: resp,
		body: bs,
	}
}

// Resp 返回 [http.Response] 实例
//
// NOTE: [http.Response.Body] 内容已经被读取且关闭。
func (resp *Response) Resp() *http.Response { return resp.resp }

// assert 执行断言；若请求本身未获得响应，则一律视为断言失败。
func (resp *Response) assert(expr bool, f *assert.Failure) *Response {
	resp.a.TB().Helper()
	resp.a.Assert(expr && resp.resp != nil, f)
	return resp
}

// Success 状态码是否在 100-399 之间
func (resp *Response) Success(msg ...any) *Response {
	resp.a.TB().Helper()
	if resp.resp == nil {
		return resp.assert(false, assert.NewFailure("Success", msg, nil))
	}
	succ := resp.resp.StatusCode >= 100 && resp.resp.StatusCode < 400
	return resp.assert(succ, assert.NewFailure("Success", msg, map[string]any{"status": resp.resp.StatusCode}))
}

// Fail 状态码是否大于 399
func (resp *Response) Fail(msg ...any) *Response {
	resp.a.TB().Helper()
	if resp.resp == nil {
		return resp.assert(false, assert.NewFailure("Fail", msg, nil))
	}
	fail := resp.resp.StatusCode >= 400
	return resp.assert(fail, assert.NewFailure("Fail", msg, map[string]any{"status": resp.resp.StatusCode}))
}

// Status 判断状态码是否与 status 相等
func (resp *Response) Status(status int, msg ...any) *Response {
	resp.a.TB().Helper()
	if resp.resp == nil {
		return resp.assert(false, assert.NewFailure("Status", msg, nil))
	}
	eq := resp.resp.StatusCode == status
	return resp.assert(eq, assert.NewFailure("Status", msg, map[string]any{"status": resp.resp.StatusCode, "val": status}))
}

// NotStatus 判断状态码是否与 status 不相等
func (resp *Response) NotStatus(status int, msg ...any) *Response {
	resp.a.TB().Helper()
	if resp.resp == nil {
		return resp.assert(false, assert.NewFailure("NotStatus", msg, nil))
	}
	neq := resp.resp.StatusCode != status
	return resp.assert(neq, assert.NewFailure("NotStatus", msg, map[string]any{"status": resp.resp.StatusCode}))
}

// Header 判断指定的报头是否与 val 相同
//
// msg 可以为空，会返回一个默认的错误提示信息
func (resp *Response) Header(key, val string, msg ...any) *Response {
	resp.a.TB().Helper()
	if resp.resp == nil {
		return resp.assert(false, assert.NewFailure("Header", msg, nil))
	}
	h := resp.resp.Header.Get(key)
	return resp.assert(h == val, assert.NewFailure("Header", msg, map[string]any{"header": key, "v1": h, "v2": val}))
}

// NotHeader 指定的报头必定不与 val 相同。
func (resp *Response) NotHeader(key, val string, msg ...any) *Response {
	resp.a.TB().Helper()
	if resp.resp == nil {
		return resp.assert(false, assert.NewFailure("NotHeader", msg, nil))
	}
	h := resp.resp.Header.Get(key)
	return resp.assert(h != val, assert.NewFailure("NotHeader", msg, map[string]any{"header": key, "v": h}))
}

// Body 断言内容与 val 相同
func (resp *Response) Body(val []byte, msg ...any) *Response {
	resp.a.TB().Helper()
	return resp.assert(bytes.Equal(resp.body, val), assert.NewFailure("Body", msg, map[string]any{"body": string(resp.body), "val": string(val)}))
}

// StringBody 断言内容与 val 相同
func (resp *Response) StringBody(val string, msg ...any) *Response {
	resp.a.TB().Helper()
	b := string(resp.body)
	return resp.assert(b == val, assert.NewFailure("StringBody", msg, map[string]any{"body": b, "val": val}))
}

// EncodingBody 断言返回内容解码后与 val 是相等的
//
// T 的类型不能为指针和函数。
func (resp *Response) EncodingBody[T any](val *T, u func([]byte, any) error, msg ...any) *Response {
	resp.a.TB().Helper()

	k := reflect.TypeFor[T]().Kind()
	if k == reflect.Pointer || k == reflect.Func || k == reflect.Chan {
		return resp.assert(false, assert.NewFailure("EncodingBody", nil, map[string]any{"err": fmt.Errorf("类型 T 的 kind %s 无效", k)}))
	}

	var v2 T
	if err := u(resp.body, &v2); err != nil {
		return resp.assert(false, assert.NewFailure("EncodingBody", nil, map[string]any{"body": string(resp.body), "err": err}))
	}

	resp.assert(internal.IsEqual(val, &v2), assert.NewFailure("EncodingBody", msg, map[string]any{"v1": val, "v2": v2}))

	return resp
}

// BodyNotEmpty 报文内容是否不为空
func (resp *Response) BodyNotEmpty(msg ...any) *Response {
	resp.a.TB().Helper()
	return resp.assert(len(resp.body) > 0, assert.NewFailure("BodyNotEmpty", msg, nil))
}

// BodyEmpty 报文内容是否为空
func (resp *Response) BodyEmpty(msg ...any) *Response {
	resp.a.TB().Helper()
	return resp.assert(len(resp.body) == 0, assert.NewFailure("BodyEmpty", msg, map[string]any{"body": resp.body}))
}

// BodyFunc 指定对 body 内容的断言方式
func (resp *Response) BodyFunc(f func(a *assert.Assertion, body []byte)) *Response {
	resp.a.TB().Helper()
	if resp.resp == nil {
		return resp.assert(false, assert.NewFailure("BodyFunc", nil, nil))
	}
	f(resp.a, slices.Clone(resp.body))
	return resp
}
