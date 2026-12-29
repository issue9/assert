// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rest

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"testing"

	"github.com/issue9/assert/v6"
)

func TestRequest_buildPath(t *testing.T) {
	srv := NewTestServer(assert.New(t, false), h)
	a := srv.Assertion()
	a.NotNil(srv)

	req := srv.NewRequest(http.MethodGet, "/get")
	a.NotNil(req)
	u, err := url.Parse(req.buildPath())
	a.NotError(err).Equal(u.Path, "/get")

	req.Param("id", "1").Query("page", "5")
	u, err = url.Parse(req.buildPath())
	a.NotError(err).Equal(u.Path+"?"+u.RawQuery, "/get?page=5")

	req = srv.NewRequest(http.MethodGet, "/users/{id}/orders/{oid}")
	a.NotNil(req)
	u, err = url.Parse(req.buildPath())
	a.NotError(err).Equal(u.Path, "/users/{id}/orders/{oid}")
	req.Param("id", "1").Param("oid", "2").Query("page", "5")
	u, err = url.Parse(req.buildPath())
	a.NotError(err).Equal(u.Path+"?"+u.RawQuery, "/users/1/orders/2?page=5")
}

func TestRequest_buildPath_URL(t *testing.T) {
	a := assert.New(t, false)

	// 参数值中的 /、? 等字符应被转义为单个路径段
	req := NewRequest(a, http.MethodGet, "http://example.com/users/{id}")
	req.Param("id", "a/b?c=1")
	u, err := url.Parse(req.buildPath())
	a.NotError(err).Equal(u.Scheme, "http").Equal(u.Host, "example.com")
	a.Equal(u.EscapedPath(), "/users/a%2Fb%3Fc=1")

	// 百分号编码中的占位符不区分大小写。
	req = NewRequest(a, http.MethodGet, "/x/%7bid%7d") // /x/{id}
	req.Param("id", "a/b")
	u, err = url.Parse(req.buildPath())
	a.NotError(err).Equal(u.EscapedPath(), "/x/a%2Fb") // /x/a/b

	// 路径已有 query 时合并，而不是拼出多个 ?
	req = NewRequest(a, http.MethodGet, "/path?foo=1").Query("bar", "2")
	a.Equal(req.buildPath(), "/path?bar=2&foo=1")

	// 参数名与 scheme/host 冲突时不应破坏基地址
	req = NewRequest(a, http.MethodGet, "http://example.com/{http}")
	req.Param("http", "val")
	a.Equal(req.buildPath(), "http://example.com/val")
}

func TestRequest_Cookie(t *testing.T) {
	a := assert.New(t, false)

	r := Get(a, "/get").
		Cookie(&http.Cookie{Name: "k1", Value: "v1"}).
		Cookie(&http.Cookie{Name: "k2", Value: "v2"}).
		Request()
	a.NotNil(r)
	c1, err := r.Cookie("k1")
	a.NotError(err).Equal(c1.Value, "v1")
	c2, err := r.Cookie("k2")
	a.NotError(err).Equal(c2.Value, "v2")
}

func TestRequest_EncodingBody(t *testing.T) {
	a := assert.New(t, false)

	r := NewRequest(a, http.MethodPost, "/body").
		EncodingBody(&bodyTest{ID: 5}, json.Marshal).
		Request()
	a.NotNil(r)
	bs, err := io.ReadAll(r.Body)
	a.NotError(err).Equal(string(bs), `{"id":5}`)
}
