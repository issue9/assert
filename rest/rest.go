// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

// Package rest 简单的 API 测试库
package rest

import (
	"bufio"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"

	"github.com/issue9/assert/v6"
)

// BuildHandler 生成用于测试的 [http.Handler] 对象
//
// 仅是简单地按以下步骤输出内容：
//   - 输出状态码 code；
//   - 输出报头 headers，以 Add 方式，而不是 set，不会覆盖原来的数据；
//   - 输出 body，如果为空字符串，则不会输出；
func BuildHandler(a *assert.Assertion, code int, body string, headers map[string]string) http.Handler {
	return http.HandlerFunc(BuildHandlerFunc(a, code, body, headers))
}

func BuildHandlerFunc(a *assert.Assertion, code int, body string, headers map[string]string) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, _ *http.Request) {
		a.TB().Helper()

		for k, v := range headers {
			w.Header().Add(k, v)
		}
		w.WriteHeader(code)

		if body != "" {
			_, err := w.Write([]byte(body))
			a.NotError(err)
		}
	}
}

// RawHTTP 通过原始数据进行比较请求和返回数据是符合要求
//
// NOTE: 具体可参考包级函数 RawHTTP。
func (srv *Server) RawHTTP(req, resp string) *Server {
	srv.Assertion().TB().Helper()
	if srv.server == nil {
		srv.assertInvalid("RawHTTP")
		return srv
	}
	RawHTTP(srv.Assertion(), srv.server.Client(), req, resp)
	return srv
}

// RawHTTP 通过原始数据进行比较请求和返回数据是符合要求
//
// reqRaw 表示原始的请求数据。其格式如下：
//
//	POST https://example.com/path HTTP/1.1
//
//	text
//
// 会忽略 HOST 报头，而是应该将主机部分直接写在请求地址中。
//
// respRaw 表示返回之后的原始数据；
//
// NOTE: 仅判断状态码、报头和实际内容是否相同，而不是直接比较两个 http.Response 的值。
func RawHTTP(a *assert.Assertion, client *http.Client, reqRaw, respRaw string) {
	if client == nil {
		client = &http.Client{}
	}
	a.TB().Helper()

	r, resp := readRaw(a, reqRaw, respRaw)
	if r == nil || resp == nil {
		return
	}

	ret, err := client.Do(r)
	a.NotError(err).NotNil(ret)
	if ret == nil {
		return
	}

	// 传输层会自动补充 Date 与 Content-Length，若期望响应未指定，则不参与比较。
	for _, k := range []string{"Date", "Content-Length"} {
		if _, ok := resp.Header[http.CanonicalHeaderKey(k)]; !ok {
			ret.Header.Del(k)
		}
	}

	compare(a, resp, ret.StatusCode, ret.Header, ret.Body)
	if ret.Body != nil {
		a.NotError(ret.Body.Close())
	}
}

// RawHandler 通过原始数据进行比较请求和返回数据是符合要求
//
// 功能上与 RawHTTP 相似，处理方式从 http.Client 变成了 http.Handler。
func RawHandler(a *assert.Assertion, h http.Handler, reqRaw, respRaw string) {
	if h == nil {
		panic("h 不能为空")
	}
	a.TB().Helper()

	r, resp := readRaw(a, reqRaw, respRaw)
	if r == nil || resp == nil {
		return
	}

	ret := httptest.NewRecorder()
	h.ServeHTTP(ret, r)

	compare(a, resp, ret.Code, ret.Header(), ret.Body)
}

func readRaw(a *assert.Assertion, reqRaw, respRaw string) (*http.Request, *http.Response) {
	a.TB().Helper()

	resp, err := http.ReadResponse(bufio.NewReader(bytes.NewBufferString(respRaw)), nil)
	a.NotError(err).NotNil(resp)

	r, err := http.ReadRequest(bufio.NewReader(bytes.NewBufferString(reqRaw)))
	a.NotError(err).NotNil(r)
	if r == nil || resp == nil {
		return nil, nil
	}
	r.RequestURI = "" // 作为 client 不需要此值

	return r, resp
}

func compare(a *assert.Assertion, resp *http.Response, status int, header http.Header, body io.Reader) {
	a.Equal(resp.StatusCode, status, "compare 断言失败，状态码的期望值 %d 与实际值 %d 不同", resp.StatusCode, status)

	// 合并期望与实际响应报头的所有键，避免遗漏实际响应多出的报头；
	// 以 Values 比较完整值列表，以覆盖重复报头。
	keys := make(map[string]struct{}, len(resp.Header)+len(header))
	for k := range resp.Header {
		keys[http.CanonicalHeaderKey(k)] = struct{}{}
	}
	for k := range header {
		keys[http.CanonicalHeaderKey(k)] = struct{}{}
	}
	for k := range keys {
		respV := resp.Header.Values(k)
		retV := header.Values(k)
		a.Equal(respV, retV, "compare 断言失败，报头 %s 的期望值 %v 与实际值 %v 不相同", k, respV, retV)
	}

	retB, err := io.ReadAll(body)
	a.NotError(err).NotNil(retB)
	respB, err := io.ReadAll(resp.Body)
	a.NotError(err).NotNil(respB)
	retB = bytes.TrimSpace(retB)
	respB = bytes.TrimSpace(respB)
	a.Equal(respB, retB, "compare 断言失败，内容的期望值与实际值不相同\n%s\n\n%s\n", respB, retB)
}
