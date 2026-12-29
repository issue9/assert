// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rest

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/issue9/assert/v6"
)

// Request 请求的参数封装
type Request struct {
	path    string
	method  string
	body    io.Reader
	queries url.Values
	cookies []*http.Cookie
	params  map[string]string
	headers map[string]string
	a       *assert.Assertion

	client *http.Client
	h      http.Handler
	s      *Server
}

// NewRequest 获取一条请求的结果
//
// method 表示请求方法
// path 表示请求的路径，域名部分无须填定。可以通过 {} 指定参数，比如：
//
//	r := NewRequest(http.MethodGet, "/users/{id}")
//
// 之后就可以使用 Params 指定 id 的具体值，达到复用的目的：
//
//	resp1 := r.Param("id", "1").Do()
//	resp2 := r.Param("id", "2").Do()
func (srv *Server) NewRequest(method, path string) *Request {
	if srv.server == nil {
		srv.assertInvalid("NewRequest")
		return NewRequest(srv.a, method, path)
	}
	req := NewRequest(srv.a, method, srv.URL()+path).Client(srv.Server().Client())
	req.s = srv
	return req
}

func (srv *Server) Get(path string) *Request { return srv.NewRequest(http.MethodGet, path) }

func (srv *Server) Put(path string, body []byte) *Request {
	return srv.NewRequest(http.MethodPut, path).Body(body)
}

// Post 发动 POST 请求
//
// body 可以为空，之后通过 [Request.Body] 之类的方法提交。
func (srv *Server) Post(path string, body []byte) *Request {
	return srv.NewRequest(http.MethodPost, path).Body(body)
}

func (srv *Server) Patch(path string, body []byte) *Request {
	return srv.NewRequest(http.MethodPatch, path).Body(body)
}

func (srv *Server) Delete(path string) *Request { return srv.NewRequest(http.MethodDelete, path) }

// NewRequest 以调用链的方式构建一个访问请求对象
func NewRequest(a *assert.Assertion, method, path string) *Request {
	return &Request{
		a:      a,
		method: method,
		path:   path,
	}
}

func Get(a *assert.Assertion, path string) *Request {
	return NewRequest(a, http.MethodGet, path)
}

func Delete(a *assert.Assertion, path string) *Request {
	return NewRequest(a, http.MethodDelete, path)
}

func Post(a *assert.Assertion, path string, body []byte) *Request {
	return NewRequest(a, http.MethodPost, path).Body(body)
}

func Put(a *assert.Assertion, path string, body []byte) *Request {
	return NewRequest(a, http.MethodPut, path).Body(body)
}

func Patch(a *assert.Assertion, path string, body []byte) *Request {
	return NewRequest(a, http.MethodPatch, path).Body(body)
}

// Handler 指定路由函数
//
// 如果指定了该值，那么 Request 生成的请求会使用参数 h 处理，
// 否则会通过 [Request.Client] 访问直接的请求地址。
func (req *Request) Handler(h http.Handler) *Request {
	if req.h != nil {
		panic("该参数已经被指定")
	}

	req.h = h
	return req
}

// Client 指定采用的客户端实例
//
// 在已经通过 [Request.Handler] 指定 [http.Handler] 参数的情况下，
// 当前函数的调用是不会起作用的。
//
// 通过 [Server.NewRequest] 创建的 [Request] 对象，已经指定了 client 对象，不再需要调用此方法。
func (req *Request) Client(c *http.Client) *Request {
	if req.h != nil {
		panic("已经指定 Request.Handler，当前函数并不会起作用！")
	}
	if req.client != nil {
		panic("该参数已经被指定")
	}

	req.client = c
	return req
}

// Query 添加一个请求参数
func (req *Request) Query(key, val string) *Request {
	if req.queries == nil {
		req.queries = url.Values{}
	}

	req.queries.Add(key, val)

	return req
}

// Cookie 添加 Cookie
func (req *Request) Cookie(c *http.Cookie) *Request {
	req.a.TB().Helper()
	req.a.NotNil(c)
	if c != nil {
		req.cookies = append(req.cookies, c)
	}
	return req
}

// Header 指定请求时的报头
func (req *Request) Header(key, val string) *Request {
	if req.headers == nil {
		req.headers = make(map[string]string, 5)
	}

	req.headers[key] = val

	return req
}

// Param 替换参数
func (req *Request) Param(key, val string) *Request {
	if req.params == nil {
		req.params = make(map[string]string, 5)
	}

	req.params[key] = val

	return req
}

// Body 指定提交的内容
func (req *Request) Body(body []byte) *Request {
	req.body = bytes.NewReader(body)
	return req
}

func (req *Request) StringBody(body string) *Request {
	req.body = bytes.NewBufferString(body)
	return req
}

// EncodingBody 指定一个未编码的对象
//
// marshal 对 obj 的编码函数，比如 [json.Marshal] 等。
func (req *Request) EncodingBody(obj any, marshal func(any) ([]byte, error)) *Request {
	req.a.TB().Helper()

	data, err := marshal(obj)
	req.a.NotError(err).NotNil(data)
	if data == nil {
		return req
	}
	return req.Body(data)
}

func (req *Request) buildPath() string {
	u, err := url.Parse(req.path)
	if err != nil {
		return req.path // 保留原值，由 http.NewRequest 报告错误
	}

	// 只替换路径部分，避免参数名与 scheme/host 冲突。同时对参数值做路径转义，使 /、? 等字符成为单个路径段。
	escaped := u.EscapedPath()
	originalEscaped := escaped
	for key, val := range req.params {
		placeholder := "{" + key + "}"
		escapedPlaceholder := url.PathEscape(placeholder)
		u.Path = strings.ReplaceAll(u.Path, placeholder, val)
		escapedVal := url.PathEscape(val)
		escaped = replaceAllFold(escaped, placeholder, escapedVal)
		escaped = replaceAllFold(escaped, escapedPlaceholder, escapedVal)
	}
	if escaped != originalEscaped {
		u.RawPath = escaped
	}

	if len(req.queries) > 0 {
		q := u.Query()
		for key, vals := range req.queries {
			for _, val := range vals {
				q.Add(key, val)
			}
		}
		u.RawQuery = q.Encode()
	}

	return u.String()
}

func replaceAllFold(s, old, new string) string {
	if old == "" {
		return s
	}

	lowerS := strings.ToLower(s)
	lowerOld := strings.ToLower(old)
	var b strings.Builder
	for start := 0; start <= len(s); {
		i := strings.Index(lowerS[start:], lowerOld)
		if i < 0 {
			b.WriteString(s[start:])
			break
		}
		i += start
		b.WriteString(s[start:i])
		b.WriteString(new)
		start = i + len(old)
	}
	return b.String()
}

// Request 生成 [http.Request] 实例
func (req *Request) Request() *http.Request {
	req.a.TB().Helper()

	r, err := http.NewRequest(req.method, req.buildPath(), req.body)
	req.a.NotError(err).NotNil(r)
	if r == nil {
		return nil
	}
	r.Close = true

	for k, v := range req.headers {
		r.Header.Add(k, v)
	}

	for _, c := range req.cookies {
		r.AddCookie(c)
	}

	return r
}
