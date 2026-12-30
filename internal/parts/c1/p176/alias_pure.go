//go:build !arm64 && !amd64

package p176

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "unsafe"
)
//go:linkname Fn4228 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p161.Fn4228
func Fn4228(*base.Module, int32) int32
//go:linkname Fn4722 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p161.Fn4722
func Fn4722(*base.Module, int32) int32
//go:linkname Fn6320 github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p161.Fn6320
func Fn6320(*base.Module, int32) int32
