//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn9999 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p177.Fn9999
func Fn9999(*base.Module, int32) int32
//go:linkname Fn10000 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p180.Fn10000
func Fn10000(*base.Module, int32) int32
//go:linkname Fn10001 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p171.Fn10001
func Fn10001(*base.Module, int32, int32, int32, int32) int32
//go:linkname Fn10002 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157.Fn10002
func Fn10002(*base.Module, int32, int32, int32, int32, int32, int32) int32
//go:linkname Fn10003 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p183.Fn10003
func Fn10003(*base.Module, int32) int32
