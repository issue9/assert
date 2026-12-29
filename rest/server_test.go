// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rest

import (
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"
)

func TestServer(t *testing.T) {
	a := assert.New(t, false)

	testServer(NewTestServer(a, h))
	testServer(NewServer(a, h))
	testServer(NewTLSServer(a, h))
}

func testServer(s *Server) {
	s.Get("/get").Do().Status(http.StatusCreated)
	s.Post("/body", nil).
		Header("content-type", "application/json").
		StringBody(`{"id":5}`).
		Do().
		Status(http.StatusCreated).
		StringBody(`{"id":6}`)

	s.Get("/not-exists").Do().Status(http.StatusNotFound)

	s.Close()
	s.Close()
}

func TestServer_Close_Nil(t *testing.T) {
	(&Server{}).Close()
}

func TestServer_Nil(t *testing.T) {
	a := assert.New(t, false)
	srv := &Server{a: a}

	a.Empty(srv.URL(), "零值 Server 不应回退到公网地址")

	m := &mockTB{}
	msrv := &Server{a: assert.New(m, false)}
	msrv.NewRequest(http.MethodGet, "/get")
	msrv.RawHTTP("GET / HTTP/1.1\r\n\r\n", "HTTP/1.1 200 OK\r\n\r\n")
	a.True(len(m.errors) > 0, "零值 Server 应报告断言失败而不是崩溃")
}
