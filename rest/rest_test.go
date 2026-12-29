// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rest

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/issue9/assert/v6"
)

type bodyTest struct {
	XMLName struct{} `json:"-" xml:"root"`
	ID      int      `json:"id" xml:"id"`
}

var h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/get" {
		w.WriteHeader(http.StatusCreated)
		return
	}

	if r.URL.Path == "/body" {
		if r.Header.Get("content-type") == "application/json" {
			b := &bodyTest{}
			bs, err := io.ReadAll(r.Body)
			if err != nil {
				fmt.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			if err := json.Unmarshal(bs, b); err != nil {
				fmt.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			b.ID++
			bs, err = json.Marshal(b)
			if err != nil {
				fmt.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Add("content-Type", "application/json;charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			w.Write(bs)
			return
		}

		if r.Header.Get("content-type") == "application/xml" {
			b := &bodyTest{}
			bs, err := io.ReadAll(r.Body)
			if err != nil {
				fmt.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			if err := xml.Unmarshal(bs, b); err != nil {
				fmt.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

			b.ID++
			bs, err = xml.Marshal(b)
			if err != nil {
				fmt.Println(err)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.Header().Add("content-Type", "application/xml;charset=utf-8")
			w.WriteHeader(http.StatusCreated)
			w.Write(bs)
			return
		}

		w.WriteHeader(http.StatusUnsupportedMediaType)
		return
	}

	w.WriteHeader(http.StatusNotFound)
})

func TestBuildHandler(t *testing.T) {
	a := assert.New(t, false)

	h := BuildHandler(a, 201, "body", map[string]string{"k1": "v1"})
	w := httptest.NewRecorder()
	r, err := http.NewRequest(http.MethodGet, "/", nil)
	a.NotError(err).NotNil(r)
	h.ServeHTTP(w, r)
	a.Equal(w.Code, 201).
		Equal(w.Header().Get("k1"), "v1")
}

var raw = []*struct {
	req, resp string
}{
	{
		req: `GET {host}/get HTTP/1.1

`,
		resp: `HTTP/1.1 201

`,
	},
	{
		req: `POST {host}/body HTTP/1.1
Host: 这行将被忽略
Content-Type: application/json
Content-Length: 8

{"id":5}

`,
		resp: `HTTP/1.1 201
Content-Type: application/json;charset=utf-8

{"id":6}

`,
	},
	{
		req: `DELETE {host}/body?page=5 HTTP/1.0
Content-Type: application/xml
Content-Length: 23

<root><id>6</id></root>

`,
		resp: `HTTP/1.0 201
Content-Type: application/xml;charset=utf-8

<root><id>7</id></root>

`,
	},
}

func TestServer_RawHTTP(t *testing.T) {
	a := assert.New(t, true)
	s := NewTestServer(a, h)

	for _, item := range raw {
		req := strings.Replace(item.req, "{host}", s.URL(), 1)
		s.RawHTTP(req, item.resp)
	}
}

func TestRawHandler(t *testing.T) {
	a := assert.New(t, true)
	host := "http://localhost:88"

	for _, item := range raw {
		req := strings.Replace(item.req, "{host}", host, 1)
		RawHandler(a, h, req, item.resp)
	}
}

type mockTB struct {
	testing.TB
	errors []string
}

func (m *mockTB) Helper() {}
func (m *mockTB) Error(args ...any) {
	m.errors = append(m.errors, fmt.Sprint(args...))
}
func (m *mockTB) Fatal(args ...any) {
	m.errors = append(m.errors, fmt.Sprint(args...))
	panic("fatal")
}

func TestRawHandler_Malformed(t *testing.T) {
	tb := &mockTB{}
	a := assert.New(tb, false)

	RawHandler(a, h, "bad request", "HTTP/1.1 200 OK\r\n\r\n")
	a.True(len(tb.errors) > 0)

	tb.errors = nil
	RawHandler(a, h, "GET / HTTP/1.1\r\nHost: example.com\r\n\r\n", "bad response")
	a.True(len(tb.errors) > 0)
}

func TestRawHTTP_Malformed(t *testing.T) {
	tb := &mockTB{}
	a := assert.New(tb, false)

	RawHTTP(a, nil, "bad request", "HTTP/1.1 200 OK\r\n\r\n")
	RawHTTP(a, nil, "GET / HTTP/1.1\r\nHost: example.com\r\n\r\n", "bad response")
	// 缺少 scheme 的绝对地址会让 client.Do 返回错误，ret 为 nil
	RawHTTP(a, nil, "GET / HTTP/1.1\r\nHost: example.com\r\n\r\n", "HTTP/1.1 200 OK\r\n\r\n")
	a.True(len(tb.errors) > 0)
}

func TestRawHandler_HeaderComparison(t *testing.T) {
	a := assert.New(t, false)
	tb := &mockTB{}
	ma := assert.New(tb, false)
	req := "GET / HTTP/1.1\r\nHost: example.com\r\n\r\n"

	// 实际响应多出的报头应被检出
	extra := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Extra", "v")
		w.WriteHeader(http.StatusOK)
	})
	RawHandler(ma, extra, req, "HTTP/1.1 200 OK\r\n\r\n")
	a.True(len(tb.errors) > 0, "实际响应多出的报头应导致失败", tb.errors)

	// 重复报头不能只比较第一个值
	tb.errors = nil
	multi := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Multi", "1")
		w.Header().Add("X-Multi", "2")
		w.WriteHeader(http.StatusOK)
	})
	RawHandler(ma, multi, req, "HTTP/1.1 200 OK\r\nX-Multi: 1\r\n\r\n")
	a.True(len(tb.errors) > 0, "重复报头应比较全部值", tb.errors)

	// 完全匹配（含重复报头）应通过
	tb.errors = nil
	RawHandler(ma, multi, req, "HTTP/1.1 200 OK\r\nX-Multi: 1\r\nX-Multi: 2\r\n\r\n")
	a.True(len(tb.errors) == 0, tb.errors)
}

func TestRawHTTP_ExtraHeader(t *testing.T) {
	a := assert.New(t, false)
	tb := &mockTB{}
	ma := assert.New(tb, false)
	srv := NewTestServer(a, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Extra", "v")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	RawHTTP(ma, srv.Server().Client(), "GET "+srv.URL()+"/ HTTP/1.1\r\n\r\n", "HTTP/1.1 200 OK\r\n\r\n")
	a.True(len(tb.errors) > 0, "实际响应多出的报头应导致失败", tb.errors)
}
