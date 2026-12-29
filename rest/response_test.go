// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package rest

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"testing"

	"github.com/issue9/assert/v6"
)

func TestRequest_Do(t *testing.T) {
	a := assert.New(t, false)

	Get(a, "/get").
		Handler(h).
		Do().
		Success().
		Status(201)

	NewRequest(a, http.MethodGet, "/not-exists").
		Handler(h).
		Do().
		Fail()

	NewRequest(a, http.MethodGet, "/get").
		Handler(BuildHandler(a, 202, "", nil)).
		Do().
		Status(202)

	Get(a, "/get").Handler(BuildHandler(a, 202, "", nil)).Do().Status(202)
	Get(a, "/get").Handler(BuildHandler(a, 203, "", nil)).Do().Status(203)
	a.Panic(func() {
		Get(a, "/get").Do()
	})
}

type obj struct {
	ID int `json:"id"`
}

func TestResponse(t *testing.T) {
	srv := NewTestServer(assert.New(t, false), h)

	srv.NewRequest(http.MethodGet, "/body").
		Header("content-type", "application/json").
		Query("page", "5").
		StringBody(`{"id":5}`).
		Do().
		Status(http.StatusCreated).
		NotStatus(http.StatusNotFound).
		Header("content-type", "application/json;charset=utf-8").
		NotHeader("content-type", "invalid value").
		Body([]byte(`{"id":6}`)).
		StringBody(`{"id":6}`).
		EncodingBody(&obj{ID: 6}, func(b []byte, a any) error { return json.Unmarshal(b, a) }).
		BodyNotEmpty()

	srv.NewRequest(http.MethodGet, "/get").
		Query("page", "5").
		Do().
		Status(http.StatusCreated).
		NotHeader("content-type", "invalid value").
		BodyEmpty()
}

func TestRequest_Request_InvalidURL(t *testing.T) {
	m := &mockTB{}
	a := assert.New(m, false)

	req := NewRequest(a, http.MethodGet, "://bad-url")
	a.NotNil(req.Request()).
		NotNil(req.Do()).
		True(len(m.errors) > 0)
}

func TestRequest_Cookie_Nil(t *testing.T) {
	m := &mockTB{}
	a := assert.New(m, false)

	req := Get(a, "/get").Cookie(nil)
	a.NotNil(req.Request()).
		True(len(m.errors) > 0)
}

func TestRequest_EncodingBody_MarshalError(t *testing.T) {
	m := &mockTB{}
	a := assert.New(m, false)

	req := NewRequest(a, http.MethodPost, "/body").
		EncodingBody(1, func(any) ([]byte, error) { return nil, errors.New("marshal failed") })
	a.NotNil(req.Request()).
		True(len(m.errors) > 0)
}

func TestResponse_Resp_BodyFunc(t *testing.T) {
	a := assert.New(t, false)

	resp := Get(a, "/").Handler(BuildHandler(a, http.StatusOK, "hello", nil)).Do()
	a.NotNil(resp.Resp()).Equal(resp.Resp().StatusCode, http.StatusOK)

	called := false
	resp.BodyFunc(func(a *assert.Assertion, body []byte) {
		called = true
		a.Equal(string(body), "hello")
	})
	a.True(called)
}
