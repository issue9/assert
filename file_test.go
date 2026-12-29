// SPDX-FileCopyrightText: 2014-2026 caixw
//
// SPDX-License-Identifier: MIT

package assert

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
)

func TestAssertion_FileExists_FileNotExists(t *testing.T) {
	a := New(t, false)

	a.FileExists("./assert.go", "a.FileExists(./assert.go) failed").
		FileNotExists("c:/win", "a.FileNotExists(c:/win) failed")

	fsys := os.DirFS("./")
	a.FileExistsFS(fsys, "assert.go", "a.FileExistsFS(./assert) failed").
		FileNotExistsFS(fsys, "win", "a.FileNotExistsFS(c:/win) failed")
}

func TestAssertion_Dir_NotDir(t *testing.T) {
	a := New(t, false)

	a.Dir("./rest", "a.Dir(./rest) failed").
		NotDir("./assert.go", "a.NotDir(./assert.go) failed")

	fsys := os.DirFS("./")
	a.DirFS(fsys, "rest", "a.DirFS(./rest) failed").
		NotDirFS(fsys, "assert.go", "a.NotDirFS(./assert.go) failed").
		NotDirFS(fsys, "not-exists-file", "a.NotDirFS(not-exists-file) failed")
}

type errStatFS struct{ err error }

func (f errStatFS) Open(name string) (fs.File, error) { return nil, f.err }

func TestAssertion_NotDir_StatError(t *testing.T) {
	out := &bytes.Buffer{}
	a := New(t, false)
	a.log = func(args ...any) { fmt.Fprint(out, args...) }

	a.NotDirFS(errStatFS{fs.ErrPermission}, "file")
	if !strings.Contains(out.String(), "NotDirFS") {
		t.Error("非 ErrNotExist 的 stat 错误不应通过 NotDirFS", out.String())
	}
	out.Reset()
	a.NotDirFS(errStatFS{fs.ErrNotExist}, "file")
	if out.Len() > 0 {
		t.Error("ErrNotExist 应通过 NotDirFS", out.String())
	}

	out.Reset()
	a.NotDir("./\x00invalid")
	if !strings.Contains(out.String(), "NotDir") {
		t.Error("非法路径的 stat 错误不应通过 NotDir", out.String())
	}
}
